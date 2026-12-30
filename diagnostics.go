package main

import (
	"adshield/engine"
	"adshield/netguard"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"io"
	"math"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

type networkPort struct {
	Name      string   `json:"name"`
	Kind      string   `json:"kind"`
	Up        bool     `json:"up"`
	Addresses []string `json:"addresses"`
}

type networkDevice struct {
	IP        string `json:"ip"`
	Interface string `json:"iface"`
	Kind      string `json:"kind"`
	Source    string `json:"source"`
	Reachable *bool  `json:"reachable"`
	engine.DNSActivity
}

// Only fixed local read operations. Never invoke a shell, scan neighbours,
// install tools, request privileges or change a network setting.
func localReport(tool string, args ...string) string {
	if runtime.GOOS != "linux" {
		return ""
	}
	for _, dir := range []string{"/usr/sbin/", "/sbin/", "/usr/bin/", "/bin/"} {
		if !exists(dir + tool) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, dir+tool, args...)
		out, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			return ""
		}
		defer out.Close()
		data, err := io.ReadAll(io.LimitReader(out, 128<<10))
		if len(data) == 128<<10 {
			cancel()
		}
		if cmd.Wait() == nil && err == nil && len(data) < 128<<10 {
			return string(data)
		}
		break
	}
	return ""
}

func boardField(paths ...string) string {
	for _, path := range paths {
		fi, err := os.Stat(path)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > 4096 {
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(f, 4097))
		f.Close()
		if err != nil || len(b) > 4096 {
			continue
		}
		v := strings.TrimSpace(strings.SplitN(string(b), "\x00", 2)[0])
		switch strings.ToLower(v) {
		case "", "default string", "system product name", "system manufacturer", "to be filled by o.e.m.", "unknown", "none":
			continue
		}
		return v
	}
	return ""
}

func portKind(base, wirelessType string) string {
	switch {
	case wirelessType == "mesh point" || exists(base+"/mesh"):
		return "mesh"
	case wirelessType != "" || exists(base+"/phy80211") || exists(base+"/wireless"):
		return "wifi"
	case exists(base + "/bridge"):
		return "bridge"
	case exists(base+"/device") && boardField(base+"/type") == "1":
		return "wired"
	}
	return "unknown"
}

func networkPorts() []networkPort {
	wireless := map[string]string{}
	name := ""
	for line := range strings.SplitSeq(localReport("iw", "dev"), "\n") {
		line = strings.TrimSpace(line)
		if n, ok := strings.CutPrefix(line, "Interface "); ok {
			name = n
		} else if kind, ok := strings.CutPrefix(line, "type "); ok && name != "" {
			wireless[name] = kind
			name = ""
		}
	}
	ports := []networkPort{}
	ints, _ := net.Interfaces()
	for _, dev := range ints {
		if dev.Flags&net.FlagLoopback != 0 || strings.Contains(dev.Name, "/") || len(ports) >= 128 {
			continue
		}
		port := networkPort{Name: dev.Name, Kind: portKind("/sys/class/net/"+dev.Name, wireless[dev.Name]), Up: dev.Flags&net.FlagUp != 0 && dev.Flags&net.FlagRunning != 0, Addresses: []string{}}
		addrs, _ := dev.Addrs()
		for _, addr := range addrs {
			if p, err := netip.ParsePrefix(addr.String()); err == nil && len(port.Addresses) < 64 {
				port.Addresses = append(port.Addresses, p.String())
			}
		}
		ports = append(ports, port)
	}
	return ports
}

// LLDP describes a neighbour's advertised capabilities, not authenticated
// identity. Do not guess roles from MAC vendors, SSID or device hostnames.
func lldpDevices(report string) []networkDevice {
	var data struct {
		Ports []struct {
			Name string   `xml:"name,attr"`
			IPs  []string `xml:"chassis>mgmt-ip"`
			Caps []struct {
				Type    string `xml:"type,attr"`
				Enabled string `xml:"enabled,attr"`
			} `xml:"chassis>capability"`
		} `xml:"interface"`
	}
	if xml.Unmarshal([]byte(report), &data) != nil {
		return nil
	}
	var devices []networkDevice
	for _, port := range data.Ports {
		roles := map[string]bool{}
		for _, cap := range port.Caps {
			if cap.Enabled == "on" {
				roles[cap.Type] = true
			}
		}
		kind := "unknown"
		switch {
		case roles["Wlan"]:
			kind = "ap"
		case roles["Router"]:
			kind = "router"
		case roles["Bridge"]:
			kind = "switch"
		}
		for _, raw := range port.IPs {
			if ip, err := netip.ParseAddr(raw); err == nil && ip.Zone() == "" && (ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast()) {
				devices = append(devices, networkDevice{IP: ip.Unmap().String(), Interface: port.Name, Kind: kind, Source: "lldp"})
			}
		}
	}
	return devices
}

func networkDevices(ports []networkPort, recent map[string]engine.DNSActivity, neighbors, arp, lldp string) []networkDevice {
	rows := map[string]networkDevice{}
	localIPs := map[string]bool{}
	kinds := map[string]string{}
	for _, port := range ports {
		kinds[port.Name] = port.Kind
		for _, raw := range port.Addresses {
			if p, err := netip.ParsePrefix(raw); err == nil {
				localIPs[p.Addr().Unmap().String()] = true
			}
		}
	}
	for addr, a := range recent {
		ip, err := netip.ParseAddr(addr)
		if err == nil && !ip.IsLoopback() && !localIPs[addr] {
			rows[addr] = networkDevice{IP: addr, Kind: "unknown", Source: "dns", DNSActivity: a}
		}
	}
	add := func(d networkDevice) {
		ip, err := netip.ParseAddr(d.IP)
		old, known := rows[d.IP]
		if err != nil || (!ip.IsGlobalUnicast() && !ip.IsLinkLocalUnicast()) || localIPs[d.IP] || kinds[d.Interface] == "" || !known && len(rows) >= 256 {
			return
		}
		if old.Interface != "" && old.Interface != d.Interface {
			// Scoped addresses may be repeated on multiple interfaces.
			old.Interface, old.Kind, old.Reachable = "", "unknown", nil
			rows[d.IP] = old
			return
		}
		if d.Reachable == nil {
			d.Reachable = old.Reachable
		}
		d.DNSActivity = old.DNSActivity
		rows[d.IP] = d
	}
	if neighbors == "" {
		for line := range strings.SplitSeq(arp, "\n") {
			f := strings.Fields(line)
			if len(f) == 6 && f[2] == "0x2" {
				add(networkDevice{IP: f[0], Interface: f[5], Kind: kinds[f[5]], Source: "neighbor"})
			}
		}
	}
	for line := range strings.SplitSeq(neighbors, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 || f[1] != "dev" || !slices.Contains(f, "lladdr") || slices.Contains(f, "FAILED") || slices.Contains(f, "INCOMPLETE") {
			continue
		}
		d := networkDevice{IP: f[0], Interface: f[2], Kind: kinds[f[2]], Source: "neighbor"}
		if slices.Contains(f, "router") {
			d.Kind = "router"
		}
		if slices.Contains(f, "REACHABLE") {
			v := true
			d.Reachable = &v
		}
		add(d)
	}
	for _, row := range lldpDevices(lldp) {
		add(row)
	}
	out := make([]networkDevice, 0, len(rows))
	for _, row := range rows {
		out = append(out, row)
	}
	slices.SortFunc(out, func(a, b networkDevice) int { return strings.Compare(a.IP, b.IP) })
	return out
}

func (a *app) networkHardware() object {
	ports := networkPorts()
	model := boardField("/tmp/sysinfo/model", "/proc/device-tree/model", "/sys/class/dmi/id/product_name")
	brand := boardField("/sys/class/dmi/id/sys_vendor", "/sys/class/dmi/id/board_vendor")
	if vendor, _, ok := strings.Cut(boardField("/proc/device-tree/compatible"), ","); brand == "" && ok {
		brand = vendor
	}
	devices := networkDevices(ports, a.e.DNSActivity(), localReport("ip", "neigh", "show"), proc("net/arp"), localReport("lldpcli", "-f", "xml", "show", "neighbors"))
	return object{"brand": brand, "model": model, "arch": runtime.GOARCH, "firmware": osName(), "interfaces": ports, "devices": devices}
}

// Linux exports /proc/net/route IPv4 addresses as native-endian integers.
// IPv6 next hops are hexadecimal network-order bytes with no colons.
func defaultGateway(routes string, v6 bool) string {
	best := uint64(1) << 32
	gateway := ""
	for line := range strings.SplitSeq(routes, "\n") {
		f := strings.Fields(line)
		var addr netip.Addr
		var flags, metric string
		base := 10
		if v6 {
			if len(f) != 10 || f[0] != strings.Repeat("0", 32) || f[1] != "00" || len(f[4]) != 32 {
				continue
			}
			b, e := hex.DecodeString(f[4])
			if e != nil {
				continue
			}
			addr, _ = netip.AddrFromSlice(b)
			if addr.IsLinkLocalUnicast() {
				addr = addr.WithZone(f[9])
			}
			metric, flags, base = f[5], f[8], 16
		} else {
			if len(f) < 8 || f[1] != "00000000" || f[7] != "00000000" || len(f[2]) != 8 {
				continue
			}
			n, e := strconv.ParseUint(f[2], 16, 32)
			if e != nil {
				continue
			}
			var b [4]byte
			binary.NativeEndian.PutUint32(b[:], uint32(n))
			addr = netip.AddrFrom4(b)
			metric, flags = f[6], f[3]
		}
		flag, e := strconv.ParseUint(flags, 16, 32)
		m, c := strconv.ParseUint(metric, base, 32)
		if e == nil && c == nil && flag&1 != 0 && flag&0x200 == 0 && m < best && !addr.Is4In6() && (addr.IsGlobalUnicast() || addr.IsLinkLocalUnicast()) {
			gateway, best = addr.String(), m
		}
	}
	return gateway
}

func resolverList(resolv string, v6 bool) []string {
	out := []string{}
	for line := range strings.SplitSeq(resolv, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "nameserver" {
			continue
		}
		ip, err := netip.ParseAddr(f[1])
		if err != nil || ip.Is6() != v6 || ip.Is4In6() || !(ip.IsGlobalUnicast() || ip.IsLoopback() || ip.IsLinkLocalUnicast()) || ip.Zone() != "" && !ip.IsLinkLocalUnicast() {
			continue
		}
		if !slices.Contains(out, ip.String()) && len(out) < 6 {
			out = append(out, ip.String())
		}
	}
	return out
}

// Only use unprivileged datagram ICMP. Inability to open/write the socket
// is an unavailable measurement, not a measurement of 100% packet loss.
func gatewayEcho(gateway string, listen func(string, string) (*icmp.PacketConn, error)) (latency, loss *float64) {
	ip, err := netip.ParseAddr(gateway)
	if err != nil {
		return nil, nil
	}
	network, bind, proto := "udp4", "0.0.0.0", 1
	var request, reply icmp.Type = ipv4.ICMPTypeEcho, ipv4.ICMPTypeEchoReply
	if ip.Is6() {
		network, bind, proto = "udp6", "::", 58
		request, reply = ipv6.ICMPTypeEchoRequest, ipv6.ICMPTypeEchoReply
	}
	sock, err := listen(network, bind)
	if err != nil {
		return nil, nil
	}
	defer sock.Close()
	dst := &net.UDPAddr{IP: net.IP(ip.AsSlice()), Zone: ip.Zone()}
	nonce := randomBytes(16)
	buf := make([]byte, 1500)
	var total time.Duration
	hits := 0
	for seq := 1; seq <= 3; seq++ {
		echo := icmp.Message{Type: request, Body: &icmp.Echo{Seq: seq, Data: nonce}}
		pkt, err := echo.Marshal(nil)
		if err != nil {
			return nil, nil
		}
		start := time.Now()
		if sock.SetDeadline(start.Add(800*time.Millisecond)) != nil {
			return nil, nil
		}
		if _, err = sock.WriteTo(pkt, dst); err != nil {
			return nil, nil
		}
		for {
			n, from, err := sock.ReadFrom(buf)
			if err != nil {
				if os.IsTimeout(err) {
					break
				}
				return nil, nil
			}
			src, ok := from.(*net.UDPAddr)
			if !ok || !src.IP.Equal(dst.IP) || dst.Zone != "" && dst.Zone != src.Zone {
				continue
			}
			ans, err := icmp.ParseMessage(proto, buf[:n])
			if err != nil || ans.Type != reply || ans.Code != 0 {
				continue
			}
			body, ok := ans.Body.(*icmp.Echo)
			if ok && body.Seq == seq && bytes.Equal(body.Data, nonce) {
				total += time.Since(start)
				hits++
				break
			}
		}
	}
	percent := math.Round(float64(3-hits)*1000/3) / 10
	if hits == 0 {
		return nil, &percent
	}
	ms := math.Round(float64(total)/float64(hits)/10000) / 100
	return &ms, &percent
}

type familyReport struct {
	Enabled      bool     `json:"enabled"`
	Addresses    []string `json:"addresses"`
	Gateway      string   `json:"gateway"`
	DNS          []string `json:"dns"`
	Status       string   `json:"status"`
	Latency      *float64 `json:"latencyMs"`
	Loss         *float64 `json:"loss"`
	Probe        string   `json:"probe"`
	DNSMs        *float64 `json:"dnsMs"`
	Filter       string   `json:"filter"`
	FilterVia    string   `json:"filterVia"`
	FilterDomain string   `json:"filterDomain"`
	Bypass       string   `json:"bypass"`
}

func familyInfo(ports []networkPort, resolv, routes string, v6 bool) familyReport {
	f := familyReport{Addresses: []string{}, DNS: resolverList(resolv, v6), Gateway: defaultGateway(routes, v6), Status: "disabled", Filter: "disabled", Bypass: "disabled"}
	for _, port := range ports {
		if !port.Up {
			continue
		}
		for _, raw := range port.Addresses {
			p, err := netip.ParsePrefix(raw)
			ip := p.Addr()
			if err != nil || ip.Is6() != v6 || ip.Is4In6() || !(ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast()) {
				continue
			}
			f.Addresses = append(f.Addresses, raw)
			if ip.IsGlobalUnicast() || f.Gateway != "" {
				f.Enabled = true
			}
		}
	}
	if f.Enabled {
		f.Status, f.Filter, f.Bypass = "unknown", "unverified", "unknown"
	}
	return f
}

// Restrict positive evidence to an address RR for the exact question.
// No unrelated Additional/Answer record or empty NOERROR is accepted.
func diagnosticAddress(m *dns.Msg, zero bool) bool {
	if m == nil || len(m.Question) != 1 || !m.Response || m.Truncated || m.Rcode != dns.RcodeSuccess || len(m.Answer) == 0 {
		return false
	}
	q := m.Question[0]
	match := false
	for _, rr := range m.Answer {
		h := rr.Header()
		if !strings.EqualFold(h.Name, q.Name) || h.Class != dns.ClassINET || h.Rrtype != q.Qtype {
			continue
		}
		var ip net.IP
		switch r := rr.(type) {
		case *dns.A:
			if q.Qtype == dns.TypeA {
				ip = r.A
			}
		case *dns.AAAA:
			if q.Qtype == dns.TypeAAAA {
				ip = r.AAAA
			}
		}
		if ip == nil || ip.IsUnspecified() != zero {
			return false
		}
		match = true
	}
	return match
}

func diagnosticLookup(server, domain string, kind uint16) *dns.Msg {
	client := dns.Client{Timeout: 1500 * time.Millisecond}
	q := new(dns.Msg).SetQuestion(domain, kind)
	m, _, err := client.Exchange(q, server)
	if err != nil || m == nil || len(m.Question) != 1 || m.Question[0] != q.Question[0] {
		return nil
	}
	return m
}

func (a *app) testFamily(report *familyReport, kind uint16) {
	resolver := ""
	if len(report.DNS) > 0 {
		resolver = net.JoinHostPort(report.DNS[0], "53")
	}
	a.measureFamily(report, kind, resolver)
}

func (a *app) measureFamily(report *familyReport, kind uint16, resolver string) {
	target := netguard.IPv4
	if kind == dns.TypeAAAA {
		target = netguard.IPv6
	}
	if !report.Enabled {
		return
	}
	report.Probe = report.Gateway
	type echo struct{ latency, loss *float64 }
	result := make(chan echo, 1)
	go func() {
		ms, loss := gatewayEcho(report.Gateway, icmp.ListenPacket)
		result <- echo{ms, loss}
	}()
	// Transport and query type are separate. The bound filter may handle
	// AAAA over UDP4 even when there is no native IPv6 system resolver.
	msg, blocked := a.e.DiagnosticQuery(true, kind, 1500*time.Millisecond)
	if blocked && diagnosticAddress(msg, true) {
		report.Filter = "verified"
		report.FilterVia = target
		report.FilterDomain = strings.TrimSuffix(msg.Question[0].Name, ".")
	}
	if resolver != "" {
		start := time.Now()
		var normal *dns.Msg
		if resolver == target {
			normal, _ = a.e.DiagnosticQuery(false, kind, 1500*time.Millisecond)
		} else {
			normal = diagnosticLookup(resolver, "example.com.", kind)
		}
		if diagnosticAddress(normal, false) {
			ms := math.Round(float64(time.Since(start))/10000) / 100
			report.DNSMs = &ms
		}
		if report.Filter == "verified" && resolver != target {
			// Only the built-in public test domain is sent to the system
			// resolver. A difference is a warning, not proof about a client.
			if diagnosticAddress(diagnosticLookup(resolver, msg.Question[0].Name, kind), false) {
				report.Bypass = "possible"
			}
		}
	}
	r := <-result
	report.Latency, report.Loss = r.latency, r.loss
	switch {
	case report.DNSMs != nil && report.Loss != nil && *report.Loss == 0:
		report.Status = "up"
	case report.DNSMs != nil || report.Latency != nil:
		report.Status = "partial"
	case report.Loss != nil && resolver != "":
		report.Status = "down"
	}
}
