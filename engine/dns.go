// DNS forwarding and sinkhole ported from
// esp32-c3-adblock, Copyright (c) 2026 zed, MIT. See LICENSE.esp32-c3-adblock.
package engine

import (
	"context"
	"errors"
	"log"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/netutil"
)

// Start binds both transports to the one endpoint chosen by the administrator.
func (e *Engine) Start() error {
	if len(e.servers) != 0 || e.ctx.Err() != nil {
		return errors.New("服务已经启动或关闭")
	}
	listen := e.live.Load().listen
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
		{Handler: e, Net: "udp", PacketConn: udp, UDPSize: 4096},
		{Handler: e, Net: "tcp", Listener: boundedListener{netutil.LimitListener(tcp, cap(e.slots))}, ReadTimeout: 4 * time.Second, IdleTimeout: func() time.Duration { return 8 * time.Second }},
	}
	for _, srv := range servers {
		started := make(chan error, 2)
		var activated atomic.Bool
		srv.NotifyStartedFunc = func() {
			activated.Store(true)
			started <- nil
		}
		e.wg.Add(1)
		go func() {
			defer e.wg.Done()
			err := srv.ActivateAndServe()
			if err != nil {
				log.Printf("%s 监听退出：%v", srv.Net, err)
			}
			started <- err
			if activated.Load() && e.ctx.Err() == nil {
				select {
				case e.listenerLost <- struct{}{}:
				default:
				}
			}
		}()
		if err = <-started; err != nil {
			_ = udp.Close()
			_ = tcp.Close()
			return err
		}
	}
	e.servers = append(e.servers, servers...)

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

// Each upstream exchange owns a connected socket. Use a fresh ID on the wire and
// verify the complete question before restoring the client ID.
func (e *Engine) forward(q *dns.Msg, tcp bool, cacheClient, addr string) (*dns.Msg, string) {
	if addr == "" {
		return nil, "NO_UPSTREAM"
	}
	slot, key := e.cacheSlot(q, cacheClient, addr, tcp)
	if slot != nil {
		if m := slot.Load().lookup(key, q.Id, time.Now()); m != nil {
			return m, ""
		}
	}
	// Cap repeated in-flight questions as well as total work, even for
	// a forwarding cycle beyond the local process.
	{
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

	select {
	case e.slots <- struct{}{}:
		defer func() { <-e.slots }()
	default:
		_ = w.WriteMsg(new(dns.Msg).SetRcode(q, dns.RcodeServerFailure))
		e.account(0, "BUSY")
		return
	}
	// The request, upstream choice and alias checks use one configuration.
	p := e.live.Load()
	name := host(q.Question[0].Name)
	result := p.decide(name)
	var failure string
	var reply *dns.Msg
	tcp := w.RemoteAddr().Network() == "tcp"
	if result == localBlock {
		reply = blocked(q)
	} else {
		reply, failure = e.forward(q, tcp, client.Addr().Unmap().String(), p.upstream)
		if failure == "" && name != "" && result == 0 && len(reply.Answer) > 0 {
			result = p.aliasDecision(reply)
			if result == localBlock {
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

	if err := w.WriteMsg(reply); err != nil {
		failure = "WRITE_FAILED"
	}
	e.account(result, failure)
}

// Do not infer aliases or cache a synthetic address from a test network.
var fakeIP = netip.MustParsePrefix("198.18.0.0/15")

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

// A CNAME query may end at the alias itself. HTTPS and SVCB can also
// steer clients to a different origin without any address records. Inspect
// only a single unambiguous route rooted at the question.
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

// For alias inference only, protect shared and sensitive destinations.
func sensitive(n string) bool {
	for part := range strings.SplitSeq(n, ".") {
		switch part {
		case "login", "auth", "oauth", "passport", "sso", "account", "accounts", "captcha", "recaptcha", "verify", "payment", "pay", "checkout", "cashier", "shop", "cart", "static", "cdn", "update", "updates", "download", "downloads", "media", "image", "images", "img", "audio", "video", "stream", "vod", "www":
			return true
		}
	}
	return false
}

func (p *policy) aliasDecision(m *dns.Msg) uint64 {
	for _, rr := range m.Answer {
		switch rr.Header().Rrtype {
		case dns.TypeCNAME, dns.TypeHTTPS, dns.TypeSVCB:
			var path aliasPath
			count := addressPath(m, &path)
			if count == 0 && len(m.Question) == 1 {
				switch m.Question[0].Qtype {
				case dns.TypeCNAME, dns.TypeHTTPS, dns.TypeSVCB:
					count = servicePath(m, &path)
				}
			}
			var result uint64
			protected := false
			for _, n := range path[:count] {
				protected = protected || sensitive(n)
				switch p.decide(n) {
				case localAllow:
					return localAllow
				case localBlock:
					result = localBlock
				}
			}
			if protected {
				return 0
			}
			return result
		}
	}
	return 0
}

// An exception on any ancestor wins, even over a more specific block.
func (p *policy) decide(n string) uint64 {
	var result uint64
	for strings.Contains(n, ".") {
		mask := p.local.lookup(n, fnv40(n))
		if mask&localAllow != 0 {
			return localAllow
		}
		result |= mask & localBlock
		_, n, _ = strings.Cut(n, ".")
	}
	return result
}
