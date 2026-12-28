// DNS forwarding, sinkhole and per-client accounting ported from
// esp32-c3-adblock, Copyright (c) 2026 zed, MIT. See LICENSE.esp32-c3-adblock.
package engine

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/netutil"
	"golang.org/x/net/publicsuffix"
)

func (e *Engine) Start(listen string) error {
	if e.core && e.live.Load().local == nil {
		return invalid
	}
	addr, err := netip.ParseAddrPort(listen)
	if err != nil || listen == e.upstream.Load().(string) || len(e.servers) != 0 || e.ctx.Err() != nil || !local(addr.Addr()) {
		return invalid
	}
	return e.serveAt(listen, e, true)
}

// StartClient accepts a single source on the optional secondary listener.
// Local diagnostics stay on the primary listener.
func (e *Engine) StartClient(bind, source string) error {
	dst, err := netip.ParseAddrPort(bind)
	src, srcErr := netip.ParseAddr(source)
	if err != nil || srcErr != nil || !dst.Addr().Is4() || !dst.Addr().IsPrivate() ||
		!src.Is4() || !src.IsPrivate() || src == dst.Addr() || dst.Port() != 5354 ||
		!e.Running() || len(e.servers) != 2 || bind == e.upstream.Load().(string) {
		return invalid
	}
	return e.serveAt(bind, dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		client, err := netip.ParseAddrPort(w.RemoteAddr().String())
		if err != nil || client.Addr().Unmap() != src {
			_ = w.WriteMsg(new(dns.Msg).SetRcode(q, dns.RcodeRefused))
			return
		}
		e.ServeDNS(w, q)
	}), false)
}

// StartPeer adds the opposite loopback family only after the primary socket.
func (e *Engine) StartPeer() error {
	if !e.Running() || len(e.servers) != 2 {
		return invalid
	}
	addr := e.servers[0].PacketConn.LocalAddr().String()
	peer := map[string]string{"127.0.0.1:5354": "[::1]:5354", "[::1]:5354": "127.0.0.1:5354"}[addr]
	if peer == "" || peer == e.upstream.Load().(string) {
		return invalid
	}
	return e.serveAt(peer, e, false)
}

// ListenerLost signals a supervised restart only after a successfully
// activated socket exits. Optional listeners that failed to bind do not
// trigger a restart loop.
func (e *Engine) ListenerLost() <-chan struct{} { return e.listenerLost }

// A stalled TCP reader must not hold a forwarding slot or prevent shutdown.
// The DNS library sets deadlines on accepted reads but writes directly to Conn.
type boundedListener struct{ net.Listener }
type boundedConn struct{ net.Conn }

func (l boundedListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return boundedConn{c}, nil
}
func (c boundedConn) Write(b []byte) (int, error) {
	if err := c.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return 0, err
	}
	return c.Conn.Write(b)
}

func (e *Engine) serveAt(listen string, handler dns.Handler, primary bool) error {
	tcp, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	udp, err := net.ListenPacket("udp", tcp.Addr().String())
	if err != nil {
		tcp.Close()
		return err
	}
	servers := []*dns.Server{
		{Handler: handler, Net: "udp", PacketConn: udp, UDPSize: 4096},
		{Handler: handler, Net: "tcp", Listener: boundedListener{netutil.LimitListener(tcp, cap(e.slots))}, ReadTimeout: 4 * time.Second, IdleTimeout: func() time.Duration { return 8 * time.Second }},
	}
	for _, srv := range servers {
		started := make(chan error, 2)
		var activated atomic.Bool
		srv.NotifyStartedFunc = func() {
			activated.Store(true)
			if primary {
				e.serving.Add(1)
			}
			started <- nil
		}
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			err := srv.ActivateAndServe()
			if err != nil {
				e.Log("error", "dns "+srv.Net+" listener stopped")
			}
			started <- err
			if activated.Load() && e.ctx.Err() == nil {
				select {
				case e.listenerLost <- struct{}{}:
				default:
				}
			}
			if primary && activated.Load() {
				e.serving.Add(-1)
			}
		}()
		if err = <-started; err != nil {
			_ = udp.Close()
			_ = tcp.Close()
			return err
		}
	}
	e.servers = append(e.servers, servers...)
	e.Log("system", "dns "+tcp.Addr().String())
	return nil
}

func local(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsLoopback() || a.IsPrivate() || a.IsLinkLocalUnicast()
}

func blocked(q *dns.Msg) *dns.Msg {
	m := new(dns.Msg).SetReply(q)
	m.RecursionAvailable = true
	question := q.Question[0]
	h := dns.RR_Header{Name: question.Name, Rrtype: question.Qtype, Class: dns.ClassINET, Ttl: 30}
	switch question.Qtype {
	case dns.TypeA:
		m.Answer = []dns.RR{&dns.A{Hdr: h, A: net.IPv4zero}}
	case dns.TypeAAAA:
		m.Answer = []dns.RR{&dns.AAAA{Hdr: h, AAAA: net.IPv6zero}}
	}
	return m
}

// Each upstream exchange owns a connected socket. Use a fresh ID on the wire and
// verify the complete question before restoring the client ID.
func (e *Engine) forward(q *dns.Msg, tcp bool, cacheClient string) (*dns.Msg, string) {
	addr := e.upstream.Load().(string)
	if e.Gateway != nil {
		if wan := e.Gateway(); wan != "" {
			addr = wan
		}
	}
	slot, key := e.cacheSlot(q, cacheClient, addr, tcp)
	if slot != nil {
		if m := slot.Load().lookup(key, q.Id, time.Now()); m != nil {
			return m, ""
		}
	}
	// Bound recursive fan-out even when an administrator manually points
	// dnsmasq at a listener whose upstream is still dnsmasq.
	if addr == "127.0.0.1:53" || addr == "[::1]:53" || e.Gateway != nil {
		key := q.Question[0]
		key.Name = strings.ToLower(key.Name)
		e.flightMu.Lock()
		if e.flights == nil {
			e.flights = make(map[dns.Question]int)
		}
		if e.flights[key] >= 4 {
			e.flightMu.Unlock()
			return nil, "BUSY"
		}
		e.flights[key]++
		e.flightMu.Unlock()
		defer func() {
			e.flightMu.Lock()
			e.flights[key]--
			if e.flights[key] == 0 {
				delete(e.flights, key)
			}
			e.flightMu.Unlock()
		}()
	}
	ctx, cancel := context.WithTimeout(e.ctx, 4*time.Second)
	defer cancel()
	copyQ := q.Copy()
	copyQ.Id = dns.Id()
	// ExchangeContext applies its deadline to the dial and both socket operations.
	// Do not let a client's EDNS size reserve up to 64 KiB per upstream query.
	c := dns.Client{Net: "udp", Timeout: 2 * time.Second, UDPSize: 1232}
	if tcp {
		c.Net = "tcp"
	} else if opt := copyQ.IsEdns0(); opt != nil {
		opt.SetUDPSize(min(1232, max(512, opt.UDPSize())))
	}
	for {
		attempt, stop := context.WithTimeout(ctx, 2*time.Second)
		m, _, err := c.ExchangeContext(attempt, copyQ, addr)
		stop()
		if err != nil {
			var netErr net.Error
			if errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) && netErr.Timeout() {
				return nil, "TIMEOUT"
			}
			return nil, "TRANSPORT"
		}
		if m == nil || !m.Response || m.Opcode != dns.OpcodeQuery || m.Id != copyQ.Id || len(m.Question) != 1 {
			return nil, "INVALID_REPLY"
		}
		a, b := q.Question[0], m.Question[0]
		if a.Qtype != b.Qtype || a.Qclass != b.Qclass || !strings.EqualFold(a.Name, b.Name) {
			return nil, "INVALID_REPLY"
		}
		if m.Truncated && c.Net == "udp" {
			c.Net = "tcp"
			continue
		}
		m.Id = q.Id
		switch m.Rcode {
		case dns.RcodeRefused:
			return m, "REFUSED"
		case dns.RcodeServerFailure:
			return m, "SERVFAIL"
		case dns.RcodeSuccess, dns.RcodeNameError:
		default:
			return m, "UPSTREAM_ERROR"
		}
		if slot != nil {
			if entry := cacheAnswer(key, m); entry != nil {
				slot.Store(entry)
			}
		}
		return m, ""
	}
}

// One local self-test at a time. The source socket, transaction and question
// identify the request without any wire flag a client could use to opt out.
type diagnosticRequest struct {
	source   netip.AddrPort
	id       uint16
	question dns.Question
	blocked  atomic.Bool
}

// DiagnosticQuery traverses the bound UDP listener and normal policy path.
// Only built-in public test names can be used. A zero upstream answer alone
// cannot establish that this engine blocked the request.
func (e *Engine) DiagnosticQuery(filter bool, kind uint16, timeout time.Duration) (*dns.Msg, bool) {
	if !e.Running() || (kind != dns.TypeA && kind != dns.TypeAAAA) {
		return nil, false
	}
	e.probeMu.Lock()
	defer e.probeMu.Unlock()
	c := dns.Client{Timeout: timeout}
	conn, err := c.Dial(e.servers[0].PacketConn.LocalAddr().String())
	if err != nil {
		return nil, false
	}
	defer conn.Close()
	src, err := netip.ParseAddrPort(conn.LocalAddr().String())
	if err != nil {
		return nil, false
	}
	name := "example.com"
	if filter {
		name = ""
		ip, now := src.Addr().Unmap(), time.Now().Unix()
		if !e.filterClient(ip.String(), ip.IsLoopback(), now) {
			return nil, false
		}
		p := e.live.Load()
		for _, n := range []string{"ad.doubleclick.net", "ad4.sina.com.cn", "pagead2.googlesyndication.com", "adreq.vivo.com.cn"} {
			if p.clientDecision(n, now, p.Clients[ip.String()]).block {
				name = n
				break
			}
		}
		if name == "" {
			return nil, false
		}
	}
	q := new(dns.Msg).SetQuestion(name+".", kind)
	request := &diagnosticRequest{source: src, id: q.Id, question: q.Question[0]}
	e.probe.Store(request)
	defer e.probe.Store(nil)
	m, _, err := c.ExchangeWithConn(q, conn)
	if err != nil || m == nil || !m.Response || m.Truncated || m.Rcode != dns.RcodeSuccess || len(m.Question) != 1 || m.Question[0] != request.question {
		return nil, false
	}
	return m, request.blocked.Load()
}

func (e *Engine) ServeDNS(w dns.ResponseWriter, q *dns.Msg) {
	client, err := netip.ParseAddrPort(w.RemoteAddr().String())
	if err != nil || !local(client.Addr()) {
		_ = w.WriteMsg(new(dns.Msg).SetRcode(q, dns.RcodeRefused))
		return
	}
	if len(q.Question) != 1 || q.Opcode != dns.OpcodeQuery || q.Response || q.Question[0].Qclass != dns.ClassINET || q.Question[0].Qtype == dns.TypeAXFR || q.Question[0].Qtype == dns.TypeIXFR || q.IsTsig() != nil {
		_ = w.WriteMsg(new(dns.Msg).SetRcode(q, dns.RcodeRefused))
		return
	}
	// A fresh nonce proves the path through dnsmasq without polluting counters.
	if e.Gateway != nil && client.Addr().IsLoopback() && q.Question[0].Qtype == dns.TypeTXT &&
		strings.HasSuffix(strings.ToLower(q.Question[0].Name), ".adshield-check.example.com.") {
		mode := "local"
		if e.Gateway() != "" {
			mode = "wan"
		}
		m := new(dns.Msg).SetReply(q)
		m.RecursionAvailable = true
		m.Answer = []dns.RR{&dns.TXT{Hdr: dns.RR_Header{Name: q.Question[0].Name, Rrtype: dns.TypeTXT, Class: dns.ClassINET}, Txt: []string{"adshield-" + mode}}}
		_ = w.WriteMsg(m)
		return
	}
	name := host(q.Question[0].Name)
	ip := client.Addr().Unmap().String()
	now := time.Now()
	tcp := w.RemoteAddr().Network() == "tcp"
	diagnostic := e.probe.Load()
	if diagnostic != nil && (tcp || diagnostic.source != client || diagnostic.id != q.Id || diagnostic.question != q.Question[0]) {
		diagnostic = nil
	}
	select {
	case e.slots <- struct{}{}:
		defer func() { <-e.slots }()
	default:
		_ = w.WriteMsg(new(dns.Msg).SetRcode(q, dns.RcodeServerFailure))
		if diagnostic == nil {
			e.account(now, ip, name, false, decision{}, "BUSY")
		}
		return
	}
	filtered := e.filterClient(ip, client.Addr().IsLoopback(), now.Unix())
	result := decision{}
	if name != "" && filtered {
		p := e.live.Load()
		result = p.clientDecision(name, now.Unix(), p.Clients[ip])
	}
	var failure string
	var reply *dns.Msg
	if result.block {
		reply = blocked(q)
	} else {
		cacheClient := ip
		if diagnostic != nil || name == "" {
			cacheClient = ""
		}
		reply, failure = e.forward(q, tcp, cacheClient)
		if failure == "" && filtered && name != "" && result.hit == "" && !result.scoped && !result.protected && len(reply.Answer) > 0 {
			// Re-read policy after the upstream round trip. An allow rule
			// added during that wait must also exempt the entire alias path.
			p := e.live.Load()
			if d := p.aliasDecision(reply, time.Now().Unix(), p.Clients[ip]); d.block {
				result = d
				reply = blocked(q)
			}
		}
	}
	if reply == nil {
		reply = new(dns.Msg).SetRcode(q, dns.RcodeServerFailure)
	}
	if !tcp {
		size := 512
		if opt := q.IsEdns0(); opt != nil {
			size = min(1232, max(size, int(opt.UDPSize())))
		}
		reply.Truncate(size)
	}
	if diagnostic != nil {
		diagnostic.blocked.Store(result.block)
		_ = w.WriteMsg(reply)
		return
	}
	if err := w.WriteMsg(reply); err != nil {
		failure = "WRITE_FAILED"
	}
	// A protected name bypasses automatic blocking immediately. Only a
	// positive address answer may qualify it for persistent allow-listing.
	if result.protected && !positiveAddress(reply) {
		filtered = false
	}
	e.account(time.Now(), ip, name, filtered, result, failure)
}

// Only follow IN records reachable from the question. Do not infer a
// redirection from unrelated Answer rows, Additional records, partial
// chains, multiple CNAME targets, cycles or mixed address/CNAME owners.
// The caller provides bounded storage for the question plus nine hops.
type aliasPath [10]string

func addressPath(m *dns.Msg, path *aliasPath) int {
	if m.Rcode != dns.RcodeSuccess || m.Truncated || len(m.Question) != 1 {
		return 0
	}
	q := m.Question[0]
	if q.Qclass != dns.ClassINET || (q.Qtype != dns.TypeA && q.Qtype != dns.TypeAAAA) {
		return 0
	}
	owner := q.Name
	for depth := range path {
		path[depth] = host(owner)
		if path[depth] == "" {
			return 0
		}
		for _, seen := range path[:depth] {
			if seen == path[depth] {
				return 0
			}
		}
		target := ""
		address := false
		for _, rr := range m.Answer {
			if rr.Header().Class != dns.ClassINET || !strings.EqualFold(owner, rr.Header().Name) {
				continue
			}
			var ip net.IP
			switch v := rr.(type) {
			case *dns.CNAME:
				if v.Target == "" || (target != "" && !strings.EqualFold(target, v.Target)) {
					return 0
				}
				target = v.Target
				continue
			case *dns.A:
				if q.Qtype != dns.TypeA || v.A.To4() == nil {
					return 0
				}
				ip = v.A
			case *dns.AAAA:
				if q.Qtype != dns.TypeAAAA || v.AAAA.To4() != nil {
					return 0
				}
				ip = v.AAAA
			default:
				continue
			}
			a, ok := netip.AddrFromSlice(ip)
			if !ok || !a.IsGlobalUnicast() || a.IsPrivate() || fakeIP.Contains(a.Unmap()) {
				return 0
			}
			address = true
		}
		if target == "" {
			if address {
				return depth + 1
			}
			return 0
		}
		if address {
			return 0
		}
		owner = target
	}
	return 0
}

func positiveAddress(m *dns.Msg) bool {
	var path aliasPath
	return addressPath(m, &path) > 0
}

// A CNAME query may end at the alias itself. HTTPS and SVCB can also
// steer clients to a different origin without any address records. Inspect
// only a single unambiguous route rooted at the question. Never use hints
// or an alias alone as positive evidence for automatic allow-listing.
func servicePath(m *dns.Msg, path *aliasPath) int {
	q := m.Question[0]
	if m.Truncated || m.Rcode != dns.RcodeSuccess || q.Qclass != dns.ClassINET {
		return 0
	}
	owner := q.Name
	for i := range path {
		n := host(owner)
		if n == "" || slices.Contains(path[:i], n) {
			return 0
		}
		path[i] = n
		var next string
		var rrtype uint16
		for _, rr := range m.Answer {
			h := rr.Header()
			if h.Class != dns.ClassINET || !strings.EqualFold(h.Name, owner) {
				continue
			}
			var target string
			switch v := rr.(type) {
			case *dns.CNAME:
				target = v.Target
			case *dns.HTTPS:
				target = v.Target
			case *dns.SVCB:
				target = v.Target
			case *dns.A, *dns.AAAA:
				return 0
			default:
				continue
			}
			if h.Rrtype != dns.TypeCNAME && h.Rrtype != q.Qtype {
				return 0
			}
			if target == "" || next != "" && (rrtype != h.Rrtype || !strings.EqualFold(target, next)) {
				return 0
			}
			next, rrtype = target, h.Rrtype
		}
		if next == "" || next == "." && rrtype != dns.TypeCNAME {
			return i + 1
		}
		owner = next
	}
	return 0
}

func (p *policy) aliasDecision(m *dns.Msg, now int64, client clientRules) decision {
	// Avoid name normalization and policy lookups for ordinary RRsets.
	for _, rr := range m.Answer {
		switch rr.Header().Rrtype {
		case dns.TypeCNAME, dns.TypeHTTPS, dns.TypeSVCB:
			return p.inspectAliases(m, now, client)
		}
	}
	return decision{}
}

func (p *policy) inspectAliases(m *dns.Msg, now int64, client clientRules) decision {
	var path aliasPath
	count := addressPath(m, &path)
	if count == 0 && len(m.Question) == 1 {
		switch m.Question[0].Qtype {
		case dns.TypeCNAME, dns.TypeHTTPS, dns.TypeSVCB:
			count = servicePath(m, &path)
		}
	}
	var match decision
	for i, n := range path[:count] {
		d := p.clientDecision(n, now, client)
		// An exception anywhere in the validated chain wins, including
		// after a suspected tracker. Avoid blocking shared content hosts.
		if d.protected || sensitive(n) || (!d.block && (d.scoped || d.hit != "")) {
			return decision{}
		}
		if i > 0 && d.block && (!d.subscribed || d.trusted) {
			match = d
			match.alias = n
		}
	}
	return match
}

type decision struct {
	scoped     bool
	alias      string
	block      bool
	hit        string
	protected  bool
	subscribed bool
	trusted    bool
}

// Exact, reviewable first-party endpoints for secure login, payments,
// updates, challenge and connectivity checks. No wildcard auto-allow.
var protected = map[string]bool{
	"accounts.google.com": true, "login.microsoftonline.com": true, "login.live.com": true,
	"appleid.apple.com": true, "account.apple.com": true, "idmsa.apple.com": true,
	"challenges.cloudflare.com": true, "www.recaptcha.net": true, "captcha.gtimg.com": true,
	"passport.bilibili.com": true, "passport.baidu.com": true, "login.taobao.com": true,
	"passport.jd.com": true, "open.weixin.qq.com": true, "login.weixin.qq.com": true,
	"auth.openai.com": true,
	"open.alipay.com": true, "cashier.alipay.com": true, "pay.weixin.qq.com": true, "www.paypal.com": true,
	"download.windowsupdate.com": true, "update.microsoft.com": true, "swscan.apple.com": true,
	"downloads.openwrt.org": true, "github.com": true, "raw.githubusercontent.com": true,
	"captive.apple.com": true, "www.msftconnecttest.com": true, "connectivitycheck.gstatic.com": true,
	"www.apple.com": true, "www.microsoft.com": true, "www.baidu.com": true, "www.google.com": true,
	"www.youtube.com": true, "www.bilibili.com": true, "www.taobao.com": true, "www.jd.com": true,
}

func sensitive(n string) bool {
	for part := range strings.SplitSeq(n, ".") {
		switch part {
		case "login", "auth", "oauth", "passport", "sso", "account", "accounts", "captcha", "recaptcha", "verify", "payment", "pay", "checkout", "cashier", "shop", "cart", "static", "cdn", "update", "updates", "download", "downloads", "media", "image", "images", "img", "audio", "video", "stream", "vod", "www":
			return true
		}
	}
	return false
}
func adLabel(n string) bool {
	first, _, _ := strings.Cut(n, ".")
	switch first {
	case "ad", "ads", "adsense", "adserver", "adservice", "doubleclick", "adtrack", "advertising", "adclick", "admob", "adsdk", "adservices":
		return true
	}
	return strings.HasPrefix(first, "ads-") || strings.HasPrefix(first, "ad-")
}

// These labels require a live exact subscription match. Do not reuse
// them to broaden the set of names eligible for remote model requests.
func dedicatedAdHost(n string) bool {
	first, rest, _ := strings.Cut(n, ".")
	head, _, _ := strings.Cut(first, "-")
	// Only subdomains qualify. In ad4.com.cn the tail is a public
	// suffix, so the label belongs to the site's apex.
	if !strings.HasPrefix(head, "ad") && head != "guanggao" {
		return false
	}
	suffix, _ := publicsuffix.PublicSuffix(rest)
	if rest == suffix {
		return false
	}
	switch head {
	case "guanggao", "adapi", "adcdn", "adscdn", "adlog", "adreq", "adpush", "adx", "adxlog", "adxserver", "adexchange", "adnetwork", "adserving", "advert", "adverts", "adserver", "adservers", "advertiser", "adclicks", "adtracker", "adunit", "adslot", "adtech", "adsdk", "adservice", "adservices":
		return true
	}
	for _, prefix := range []string{"ads", "ad", "adserver"} {
		digits, ok := strings.CutPrefix(head, prefix)
		if ok && len(digits) > 0 && len(digits) <= 3 && strings.Trim(digits, "0123456789") == "" {
			return true
		}
	}
	return false
}
func (p *policy) trustedEvidence(n string, evidence uint64) bool {
	enabled := p.enabled
	mask := evidence & enabled
	if mask == 0 {
		return false
	}
	if mask&(mask-1) != 0 || evidence&adEvidence != 0 {
		return true
	}
	if len(p.labels) == 0 {
		return false
	}
	label, rest, _ := strings.Cut(n, ".")
	if _, ok := slices.BinarySearch(p.labels, label); !ok {
		return false
	}
	suffix, _ := publicsuffix.PublicSuffix(rest)
	return rest != suffix && !sensitive(n) && !protected[n]
}
func (p *policy) decide(n string, now int64) decision {
	// Scan every applicable allow exception before any deny, preserving
	// the upstream parent walk only for explicitly configured tree rules.
	var manual Rule
	auto := ""
	localDeny := false
	for key := n; strings.Contains(key, "."); {
		if p.local != nil {
			mask := p.local.lookup(key, fnv40(key))
			if mask&localAllow != 0 {
				return decision{hit: "local allow"}
			}
			localDeny = localDeny || mask&localBlock != 0
		}
		if r, ok := p.White[key]; ok && r.Enabled && (r.Expires == 0 || r.Expires > now) && (key == n || r.Subdomains) {
			return decision{hit: r.Batch + " " + key}
		}
		if r, ok := p.Black[key]; ok && r.Enabled && (r.Expires == 0 || r.Expires > now) && (key == n || r.Subdomains) {
			if r.Source == "manual" && manual.Domain == "" {
				manual = r
			} else if r.Source == "subscription" {
				auto = r.Batch + " " + key
			}
		}
		_, key, _ = strings.Cut(key, ".")
	}
	if manual.Domain != "" {
		return decision{block: true, hit: manual.Batch + " " + manual.Domain}
	}
	if localDeny {
		return decision{block: true, hit: "local block"}
	}
	if protected[n] {
		return decision{protected: true}
	}
	if sensitive(n) {
		return decision{}
	}
	evidence := p.unified.lookup(n, fnv40(n))
	mask := evidence & p.enabled
	if mask != 0 {
		trusted := p.trustedEvidence(n, evidence)
		if !trusted {
			auto = ""
		}
		return decision{block: true, subscribed: true, hit: auto, trusted: trusted}
	}
	return decision{}
}
