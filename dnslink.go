package main

// OpenWrt DNS integration. The authenticated web service stays unprivileged.
// The separate procd guard accepts three fixed operations over a group-only
// Unix socket. No shell, filename, resolver or configuration text comes from
// an HTTP request. Changes live in tmpfs for the current service lifetime.
import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/miekg/dns"
)

const linkDir = "/var/run/adshield-link"
const linkSocket = linkDir + "/control"
const wanFile = linkDir + "/upstream"
const resolvers = "/tmp/resolv.conf.d/resolv.conf.auto"
const linkConf = "90-adshield.conf"
const dhcpPath = "/etc/config/dhcp"

type linkStatus struct {
	Rules    int      `json:"rules"`
	State    string   `json:"state"`
	Families []string `json:"families"`
	Targets  []string `json:"targets"`
	Upstream string   `json:"upstream"`
	Active   bool     `json:"active"`
	Verified bool     `json:"verified"`
	Token    string   `json:"token,omitempty"`
	dir      string
	config   string
}
type linkRequest struct {
	Action, Token string
	Confirm       bool
}

func wanOverride() string {
	b, err := os.ReadFile(wanFile)
	if err != nil {
		return ""
	}
	p, err := netip.ParseAddrPort(string(b))
	if err != nil || !p.Addr().IsGlobalUnicast() || p.Port() != 53 {
		return ""
	}
	return p.String()
}
func (a *app) dnsLink(body []byte) (any, error) {
	var r linkRequest
	if json.Unmarshal(body, &r) != nil {
		return nil, bad
	}
	switch r.Action {
	case "check":
	case "apply", "undo":
		if !r.Confirm || len(r.Token) != 64 {
			return nil, bad
		}
	default:
		return nil, bad
	}
	if !a.service || a.lanClient != "" || a.e.Gateway == nil {
		return linkStatus{State: "standalone", Rules: a.e.LoadedDomains()}, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.cfg.Settings
	if r.Action != "undo" && a.e.Gateway() == "" && (s.DNS != a.actual.DNS || s.Upstream != a.actual.Upstream || !s.canLink()) {
		return linkStatus{State: "custom", Rules: a.e.LoadedDomains()}, nil
	}
	out, err := guardRequest(r)
	if err != nil {
		return linkStatus{State: "unavailable", Rules: a.e.LoadedDomains()}, nil
	}
	if r.Action != "check" {
		a.e.Log("network", "dnsmasq "+r.Action+" "+out.State)
	}
	out.Rules = a.e.LoadedDomains()
	return out, nil
}

func guardRequest(r linkRequest) (linkStatus, error) {
	var out linkStatus
	c, err := net.DialTimeout("unix", linkSocket, time.Second)
	if err != nil {
		return out, err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(45 * time.Second))
	if err = json.NewEncoder(c).Encode(r); err == nil {
		err = json.NewDecoder(io.LimitReader(c, 4096)).Decode(&out)
	}
	return out, err
}

// The root CLI uses the same short-lived confirmation token as the web UI.
// A concurrent config or session change invalidates the second request.
func controlLink(action string, send func(linkRequest) (linkStatus, error)) (linkStatus, error) {
	if action != "check" && action != "apply" && action != "undo" {
		return linkStatus{}, bad
	}
	v, err := send(linkRequest{Action: "check"})
	if err != nil || action == "check" {
		return v, err
	}
	if action == "undo" && !v.Active {
		return linkStatus{State: "inactive"}, nil
	}
	if action == "apply" && (v.Active || v.State != "ready") {
		return v, nil
	}
	if len(v.Token) != 64 {
		return linkStatus{State: "changed"}, nil
	}
	v, err = send(linkRequest{Action: action, Confirm: true, Token: v.Token})
	if err == nil && action == "undo" && v.Active && v.State != "restoreFailed" {
		return linkStatus{State: "changed"}, nil
	}
	return v, err
}

func dnsControl(action string) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("请使用路由器 root 账号管理 DNS 接入")
	}
	v, err := controlLink(action, guardRequest)
	if err != nil {
		return fmt.Errorf("无法确认 DNS 接入状态，请检查广告卫士和 dnslink 守护进程：%w", err)
	}
	if len(v.Targets) != 0 {
		fmt.Println("dnsmasq 53 →", strings.Join(v.Targets, " / "), "独立上游", v.Upstream)
	}
	switch v.State {
	case "ready":
		fmt.Println("检测通过，尚未接入。确认后运行 adshield -dns-apply。")
		return nil
	case "connected":
		if v.Active && v.Verified {
			fmt.Println("已验证 dnsmasq 经 TCP 和 UDP 转到广告卫士。实际设备是否使用此路径仍需从客户端验证。")
			return nil
		}
	case "restored", "inactive":
		fmt.Println("没有活动的临时转发，已保留原有 DHCP 配置。")
		return nil
	}
	messages := map[string]string{
		"unavailable":   "无法读取监听或防火墙状态，请检查 netstat 和 nft 权限",
		"no53":          "未发现 dnsmasq 的局域网 53 监听，请检查服务及端口占用",
		"port":          "DNS 监听不完整，请检查所用协议栈的 53 和 5354 端口是否同时支持 UDP 与 TCP",
		"loop":          "已有回环转发，可能形成循环，请先核对 dnsmasq 与广告卫士上游",
		"custom":        "存在自定义 DNS 配置或待提交的 DHCP 修改，请手工核对",
		"proxy":         "检测到代理或其他 DNS 服务，保留原有配置",
		"bypass":        "存在独立 DHCP DNS 或重定向规则，请核对设备实际收到的解析地址",
		"wan":           "未找到可用的独立上游，请检查 WAN DNS 是否可达且未指向本机",
		"changed":       "配置或会话已变化，请重新检测",
		"backup":        "快照写入失败，请检查临时目录空间和权限",
		"broken":        "当前转发未通过验证，可执行 adshield -dns-rollback",
		"reverted":      "接入验证失败，已自动撤销临时转发",
		"restoreFailed": "撤销未完成，请检查 dnsmasq 和临时配置，保留 /var/run/adshield-link 备份",
	}
	if msg := messages[v.State]; msg != "" {
		return fmt.Errorf("%s（%s）", msg, v.State)
	}
	return fmt.Errorf("未确认 DNS 状态（%s）", v.State)
}

func systemCommand(path string, args ...string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 9*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LC_ALL=C"}
	b, err := cmd.Output()
	return string(b), err == nil
}

func localIPs() map[netip.Addr]bool {
	m := map[netip.Addr]bool{}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	for _, a := range addrs {
		if p, err := netip.ParsePrefix(a.String()); err == nil {
			m[p.Addr().Unmap()] = true
		}
	}
	return m
}
func candidates(raw string, local map[netip.Addr]bool) []string {
	if local == nil {
		return nil // Cannot rule out a resolver pointing at this router.
	}
	var out []string
	for l := range strings.SplitSeq(raw, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || f[0] != "nameserver" {
			continue
		}
		a, err := netip.ParseAddr(f[1])
		a = a.Unmap()
		if err != nil || !a.IsGlobalUnicast() || a.Zone() != "" || local[a] || a.IsLoopback() || a.IsLinkLocalUnicast() {
			continue
		}
		v := netip.AddrPortFrom(a, 53).String()
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
		if len(out) == 3 {
			break
		}
	}
	return out
}
func independent(server string) bool {
	for _, kind := range []uint16{dns.TypeA, dns.TypeAAAA} {
		q := new(dns.Msg).SetQuestion("example.com.", kind)
		c := dns.Client{Timeout: 1200 * time.Millisecond}
		if m, _, err := c.Exchange(q, server); err == nil && len(m.Question) == 1 && m.Question[0] == q.Question[0] && diagnosticAddress(m, false) {
			return true
		}
	}
	return false
}

// A fresh, zero-TTL TXT query must arrive at the managed listener. Testing
// :5354 directly is insufficient to verify actual forwarding through :53.
func traceLink(endpoint, mode string) bool {
	for _, proto := range []string{"udp", "tcp"} {
		q := new(dns.Msg).SetQuestion(secret(12)+".adshield-check.example.com.", dns.TypeTXT)
		c := dns.Client{Net: proto, Timeout: 750 * time.Millisecond}
		m, _, err := c.Exchange(q, endpoint)
		if err != nil || !m.Response || m.Rcode != 0 || len(m.Question) != 1 || m.Question[0] != q.Question[0] || len(m.Answer) != 1 {
			return false
		}
		t, ok := m.Answer[0].(*dns.TXT)
		if !ok || !strings.EqualFold(t.Hdr.Name, q.Question[0].Name) || len(t.Txt) != 1 || t.Txt[0] != "adshield-"+mode {
			return false
		}
	}
	return true
}
func listening(report string) (families, targets []string) {
	var lanUDP, lanTCP, udp, tcp [2]bool
	var u, t [2]bool
	for l := range strings.SplitSeq(report, "\n") {
		row := strings.Fields(l)
		if len(row) < 6 {
			continue
		}
		pos := strings.LastIndex(row[3], ":")
		if pos < 0 {
			continue
		}
		ip, err := netip.ParseAddr(strings.TrimSuffix(strings.TrimPrefix(row[3][:pos], "["), "]"))
		if err != nil {
			continue
		}
		proto := strings.TrimSuffix(row[0], "6")
		owner := row[len(row)-1]
		n := 0
		if ip.Is6() {
			n = 1
		}
		switch row[3][pos+1:] {
		case "53":
			if !strings.HasSuffix(owner, "/dnsmasq") {
				continue
			}
			if ip.IsGlobalUnicast() || ip.IsUnspecified() {
				lanUDP[n] = lanUDP[n] || proto == "udp"
				lanTCP[n] = lanTCP[n] || proto == "tcp"
			}
			if ip.IsLoopback() || ip.IsUnspecified() {
				if proto == "udp" {
					udp[n] = true
				}
				if proto == "tcp" {
					tcp[n] = true
				}
			}
		case "5354":
			if !ip.IsLoopback() || !strings.HasSuffix(owner, "/adshield") {
				continue
			}
			if proto == "udp" {
				u[n] = true
			}
			if proto == "tcp" {
				t[n] = true
			}
		}
	}
	for i, v := range []string{"127.0.0.1", "::1"} {
		if lanUDP[i] || lanTCP[i] {
			families = append(families, []string{"IPv4", "IPv6"}[i])
			if lanUDP[i] && lanTCP[i] && udp[i] && tcp[i] && u[i] && t[i] {
				targets = append(targets, v+"#5354")
			}
		}
	}
	return
}
func addrFor(t, port string) string { return net.JoinHostPort(strings.TrimSuffix(t, "#5354"), port) }
func confText(targets []string) string {
	return "# AdShield managed DNS session\nno-resolv\nserver=" + strings.Join(targets, "\nserver=") + "\n"
}

// Examine only explicit destination port matches. A source-port match,
// a comment, and a plain accept rule are not DNS redirections.
func redirectsDNS(line string) bool {
	line, _, _ = strings.Cut(line, " comment ")
	_, ports, ok := strings.Cut(" "+line+" ", " dport ")
	if !ok {
		return false
	}
	match, _, set := strings.Cut(strings.TrimSpace(ports), "}")
	if !set || !strings.HasPrefix(match, "{") {
		match, _, _ = strings.Cut(ports, " ")
	}
	if !strings.Contains(" "+ports, " redirect ") && !strings.Contains(" "+ports, " dnat ") && !strings.Contains(" "+ports, " tproxy ") {
		return false
	}
	for part := range strings.SplitSeq(strings.Trim(match, "{ "), ",") {
		part = strings.TrimSpace(part)
		if part == "53" || part == "5354" {
			return true
		}
		if lo, hi, ok := strings.Cut(part, "-"); ok {
			a, e1 := strconv.Atoi(lo)
			b, e2 := strconv.Atoi(hi)
			if e1 == nil && e2 == nil && (a <= 53 && 53 <= b || a <= 5354 && 5354 <= b) {
				return true
			}
		}
	}
	return false
}

// Stream potentially large rulesets. No rule is logged or changed.
func redirectRisk() string {
	path, err := exec.LookPath("nft")
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-n", "list", "ruleset")
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return "unavailable"
	}
	scan := bufio.NewScanner(out)
	found := false
	for scan.Scan() {
		if redirectsDNS(scan.Text()) {
			found = true
			break
		}
	}
	out.Close()
	err = cmd.Wait()
	if found {
		return "bypass"
	}
	if scan.Err() != nil || err != nil {
		return "unavailable"
	}
	return ""
}
func configRisk(data string) string {
	for l := range strings.SplitSeq(data, "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		key, val, _ := strings.Cut(l, "=")
		switch strings.TrimSpace(key) {
		case "dhcp-option", "dhcp-option-force":
			for opt := range strings.SplitSeq(val, ",") {
				opt = strings.TrimSpace(opt)
				if strings.HasPrefix(opt, "tag:") || strings.HasPrefix(opt, "vendor:") {
					continue
				}
				switch opt {
				case "6", "option:dns-server", "option6:dns-server", "option6:23":
					return "bypass"
				}
				break
			}
		case "server":
			if strings.Contains(val, "127.0.0.1#5354") || strings.Contains(val, "::1#5354") {
				return "loop"
			}
			return "custom"
		case "resolv-file":
			if val != resolvers {
				return "custom"
			}
		case "no-resolv", "servers-file", "port", "rev-server", "dnssec", "address", "all-servers", "dns-loop-detect", "proxy-dnssec":
			return "custom"
		case "conf-file":
			if val != "/etc/dnsmasq.conf" && val != "/usr/share/dnsmasq/dhcpbogushostname.conf" && val != "/usr/share/dnsmasq/rfc6761.conf" {
				return "custom"
			}
		}
	}
	return ""
}

// DHCP options such as a gateway (3) or NTP (42) do not change DNS.
func dhcpDNS(raw string) bool {
	for line := range strings.SplitSeq(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || (f[0] != "list" && f[0] != "option") {
			continue
		}
		switch strings.Trim(f[1], "'\"") {
		case "dns":
			return true
		case "dhcp_option", "dhcp_option_force":
			value := strings.Trim(strings.Join(f[2:], " "), "'\"")
			if configRisk("dhcp-option="+value) == "bypass" {
				return true
			}
		}
	}
	return false
}

func safeFolder(path string) bool {
	f, err := os.Lstat(path)
	return err == nil && f.IsDir() && f.Mode().Perm()&0022 == 0 && f.Sys().(*syscall.Stat_t).Uid == 0
}
func inspectLink() linkStatus {
	out := linkStatus{State: "unavailable"}
	report, ok := systemCommand("netstat", "-lnptu")
	if !ok {
		return out
	}
	out.Families, out.Targets = listening(report)
	if len(out.Families) == 0 {
		out.State = "no53"
		return out
	}
	if len(out.Families) != len(out.Targets) {
		out.State = "port"
		return out
	}
	out.State = "custom"
	configs, _ := filepath.Glob("/var/etc/dnsmasq.conf.*")
	if len(configs) != 1 {
		return out
	}
	out.config = configs[0]
	b, err := os.ReadFile(out.config)
	if err != nil {
		return out
	}
	raw := string(b)
	extra, err := os.ReadFile("/etc/dnsmasq.conf")
	if err != nil {
		return out
	}
	if risk := configRisk(raw + "\n" + string(extra)); risk != "" {
		out.State = risk
		return out
	}
	if !strings.Contains(raw, "resolv-file="+resolvers+"\n") || strings.Count(raw, "conf-dir=") != 1 || strings.Contains(string(extra), "conf-dir=") {
		return out
	}
	for l := range strings.SplitSeq(raw, "\n") {
		if strings.HasPrefix(l, "conf-dir=") {
			out.dir = strings.TrimPrefix(l, "conf-dir=")
		}
	}
	if !strings.HasPrefix(out.dir, "/tmp/dnsmasq.") || !strings.HasSuffix(out.dir, ".d") || filepath.Dir(out.dir) != "/tmp" || !safeFolder(out.dir) {
		return out
	}
	entries, err := os.ReadDir(out.dir)
	if err != nil || len(entries) != 0 {
		return out
	}
	changes, ok := systemCommand("uci", "changes", "dhcp")
	if !ok || changes != "" {
		return out
	}
	dhcp, err := os.ReadFile(dhcpPath)
	if err != nil {
		return out
	}
	if dhcpDNS(string(dhcp)) {
		out.State = "bypass"
		return out
	}
	for _, p := range []string{"openclash", "passwall", "passwall2", "adguardhome", "smartdns", "mosdns", "https-dns-proxy", "homeproxy", "nikki", "sing-box", "openbox", "open-box"} {
		if _, err := os.Stat("/etc/init.d/" + p); err == nil {
			if _, ok := systemCommand("/etc/init.d/"+p, "running"); ok {
				out.State = "proxy"
				return out
			}
		}
	}
	if risk := redirectRisk(); risk != "" {
		out.State = risk
		return out
	}
	for _, target := range out.Targets {
		if !traceLink(addrFor(target, "5354"), "local") {
			out.State = "port"
			return out
		}
	}
	out.State = "wan"
	auto, err := os.ReadFile(resolvers)
	if err != nil {
		return out
	}
	for _, s := range candidates(string(auto), localIPs()) {
		if independent(s) {
			out.Upstream = s
			break
		}
	}
	if out.Upstream == "" {
		return out
	}
	out.State = "ready"
	out.Token = out.planToken(b, extra, dhcp, auto)
	return out
}

// Bind confirmation to every inspected file, including the optional directives
// in /etc/dnsmasq.conf. Hash file boundaries as well as the contents.
func (s linkStatus) planToken(conf, extra, dhcp, auto []byte) string {
	h := sha256.New()
	for _, b := range [][]byte{conf, extra, dhcp, auto, []byte(confText(s.Targets)), []byte(s.Upstream)} {
		fmt.Fprintf(h, "%d:", len(b))
		h.Write(b)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

type dnsGuard struct {
	current  linkStatus
	failures int
}

func (g *dnsGuard) verify() bool {
	if wanOverride() != g.current.Upstream || !g.current.Active {
		return false
	}
	for _, t := range g.current.Targets {
		// dnsmasq can use either upstream even for a query received on IPv6.
		if !traceLink(addrFor(t, "5354"), "wan") || !traceLink(addrFor(t, "53"), "wan") {
			return false
		}
	}
	return true
}
func (g *dnsGuard) restart() bool {
	_, ok := systemCommand("/etc/init.d/dnsmasq", "restart")
	return ok
}

// A TCP handshake alone can succeed while the UDP socket is still missing.
// Resolve a local record over each transport without depending on WAN access.
func localDNSReady(endpoint string) bool {
	for _, proto := range []string{"udp", "tcp"} {
		q := new(dns.Msg).SetQuestion("localhost.", dns.TypeA)
		c := dns.Client{Net: proto, Timeout: 300 * time.Millisecond}
		m, _, err := c.Exchange(q, endpoint)
		if err != nil || !diagnosticAddress(m, false) || m.Question[0] != q.Question[0] {
			return false
		}
	}
	return true
}

func (g *dnsGuard) restore() linkStatus {
	v := g.current
	if !v.Active {
		return linkStatus{State: "inactive"}
	}
	v.State = "restoreFailed"
	v.Verified = false
	path := filepath.Join(v.dir, linkConf)
	if !safeFolder(v.dir) {
		return v
	}
	if b, err := os.ReadFile(path); err == nil {
		if string(b) != confText(v.Targets) || os.Remove(path) != nil {
			return v
		}
	} else if !os.IsNotExist(err) {
		return v
	}
	// Keep the independent upstream until the old dnsmasq process has exited.
	if !g.restart() {
		return v
	}
	for i := 0; i < 12; i++ {
		ready := len(v.Targets) != 0
		for _, t := range v.Targets {
			if !localDNSReady(addrFor(t, "53")) {
				ready = false
				break
			}
		}
		if ready {
			for _, p := range []string{wanFile, linkDir + "/session"} {
				if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
					return v
				}
			}
			g.current = linkStatus{}
			g.failures = 0
			return linkStatus{State: "restored"}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return v
}

func (g *dnsGuard) apply(v linkStatus) linkStatus {
	fail := linkStatus{State: "backup"}
	snapshots := make(map[string][]byte)
	for dest, src := range map[string]string{"dhcp": dhcpPath, "dnsmasq": v.config, "resolv": resolvers, "extra": "/etc/dnsmasq.conf"} {
		b, err := os.ReadFile(src)
		if err != nil {
			return fail
		}
		snapshots[dest] = b
	}
	if v.planToken(snapshots["dnsmasq"], snapshots["extra"], snapshots["dhcp"], snapshots["resolv"]) != v.Token {
		return linkStatus{State: "changed"}
	}
	for name, b := range snapshots {
		if atomicWrite(linkDir+"/"+name+".before", b) != nil {
			return fail
		}
	}
	v.Active = true
	v.Token = secret(32)
	session, _ := json.Marshal(struct {
		Dir    string
		Status linkStatus
	}{v.dir, v})
	if atomicWrite(linkDir+"/session", session) != nil {
		return fail
	}
	// The daemon can read only the upstream, not the backups or session.
	if atomicWrite(wanFile, []byte(v.Upstream)) != nil || os.Chmod(wanFile, 0644) != nil {
		os.Remove(wanFile)
		os.Remove(linkDir + "/session")
		return fail
	}
	cancel := func() linkStatus {
		os.Remove(wanFile)
		os.Remove(linkDir + "/session")
		return linkStatus{State: "changed"}
	}
	for _, t := range v.Targets {
		if !traceLink(addrFor(t, "5354"), "wan") {
			return cancel()
		}
	}
	if !safeFolder(v.dir) {
		return cancel()
	}
	tmp, err := os.CreateTemp(v.dir, ".adshield-")
	if err != nil {
		return cancel()
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.WriteString(confText(v.Targets))
	if tmp.Close() != nil || err != nil || os.Chmod(tmp.Name(), 0644) != nil || os.Link(tmp.Name(), filepath.Join(v.dir, linkConf)) != nil {
		return cancel()
	}
	os.Remove(tmp.Name())
	g.current = v
	if g.restart() {
		for i := 0; i < 8; i++ {
			time.Sleep(450 * time.Millisecond)
			if g.verify() && independent(v.Upstream) {
				g.current.Verified = true
				g.current.State = "connected"
				return g.current
			}
		}
	}
	result := g.restore()
	if !result.Active {
		result.State = "reverted"
	}
	return result
}
func (g *dnsGuard) handle(r linkRequest) linkStatus {
	if g.current.Active {
		if r.Action == "undo" && r.Confirm && same(g.current.Token, r.Token) {
			return g.restore()
		}
		v := g.current
		v.Verified = g.verify()
		if !v.Verified {
			v.State = "broken"
		} else if risk := redirectRisk(); risk != "" {
			v.State = risk
			v.Verified = false
		}
		return v
	}
	if r.Action == "undo" {
		return linkStatus{State: "inactive"}
	}
	v := inspectLink()
	if r.Action == "apply" && v.State == "ready" {
		if !r.Confirm || !same(v.Token, r.Token) {
			return linkStatus{State: "changed"}
		}
		return g.apply(v)
	}
	return v
}

func (g *dnsGuard) watch() {
	if !g.current.Active {
		return
	}
	auto, _ := os.ReadFile(resolvers)
	if !slices.Contains(candidates(string(auto), localIPs()), g.current.Upstream) || !g.verify() {
		g.failures++
		if g.failures >= 2 {
			g.restore()
		}
	} else {
		g.failures = 0
	}
}

func runGuard() error {
	syscall.Umask(0022)
	if os.Geteuid() != 0 || !exists("/etc/openwrt_release") || !exists("/etc/init.d/dnsmasq") {
		return bad
	}
	if err := os.Mkdir(linkDir, 0755); err != nil && !os.IsExist(err) {
		return err
	}
	if !safeFolder(linkDir) {
		return bad
	}
	lock, err := os.OpenFile(linkDir+"/lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return conflict
	}
	var g dnsGuard
	if b, err := os.ReadFile(linkDir + "/session"); err == nil {
		var saved struct {
			Dir    string
			Status linkStatus
		}
		if json.Unmarshal(b, &saved) != nil || len(saved.Status.Targets) == 0 || filepath.Dir(saved.Dir) != "/tmp" || !strings.HasPrefix(saved.Dir, "/tmp/dnsmasq.") {
			return bad
		}
		g.current = saved.Status
		g.current.dir = saved.Dir
		if g.restore().Active {
			return conflict
		}
	}
	group, err := os.ReadFile("/etc/group")
	if err != nil {
		return err
	}
	gid := 0
	for line := range strings.SplitSeq(string(group), "\n") {
		f := strings.Split(line, ":")
		if len(f) >= 3 && f[0] == "adshield" {
			gid, _ = strconv.Atoi(f[2])
			break
		}
	}
	if gid <= 0 {
		return bad
	}
	os.Remove(linkSocket)
	sock, err := net.ListenUnix("unix", &net.UnixAddr{Name: linkSocket, Net: "unix"})
	if err != nil {
		return err
	}
	defer sock.Close()
	if os.Chmod(linkSocket, 0660) != nil || os.Chown(linkSocket, 0, gid) != nil {
		return bad
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(done)
	go func() { <-done; sock.Close() }()
	next := time.Now()
	for {
		if time.Now().After(next) {
			g.watch()
			next = time.Now().Add(4 * time.Second)
		}
		sock.SetDeadline(time.Now().Add(time.Second))
		c, err := sock.AcceptUnix()
		if err != nil {
			if n, ok := err.(net.Error); ok && n.Timeout() {
				continue
			}
			g.restore()
			return err
		}
		c.SetReadDeadline(time.Now().Add(time.Second))
		var r linkRequest
		if json.NewDecoder(io.LimitReader(c, 512)).Decode(&r) == nil && (r.Action == "check" || r.Action == "apply" || r.Action == "undo") {
			_ = json.NewEncoder(c).Encode(g.handle(r))
		}
		c.Close()
	}
}

func dnsCommand(arg string) (bool, error) {
	switch arg {
	case "-dns-guard":
		return true, runGuard()
	case "-dns-check":
		return true, dnsControl("check")
	case "-dns-apply":
		return true, dnsControl("apply")
	case "-dns-rollback":
		return true, dnsControl("undo")
	}
	return false, nil
}
