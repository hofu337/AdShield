//go:build !dnscore

package main

import (
	"adshield/engine"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/icmp"
)

func TestDiagnosticFamilies(t *testing.T) {
	ports := []networkPort{
		{Name: "eth0", Up: true, Addresses: []string{"192.168.1.20/24", "fe80::55/64"}},
		{Name: "wan6", Addresses: []string{"2001:db8::1/64"}},
	}
	resolv := "nameserver 127.0.0.1\nnameserver 127.0.0.1\nnameserver ::1\nnameserver ::ffff:1.2.3.4\nnameserver ff02::1\nnameserver a.test"
	row := func(last byte, flags string, metric int) string {
		gw := binary.NativeEndian.Uint32([]byte{192, 168, 1, last})
		return fmt.Sprintf("eth0 00000000 %08X %s 0 0 %d 00000000 0 0 0\n", gw, flags, metric)
	}
	route := row(3, "0003", 5) + row(2, "0203", 1) + row(1, "0003", 2) + row(4, "0003", 5)
	v4 := familyInfo(ports, resolv, route, false)
	if !v4.Enabled || v4.Gateway != "192.168.1.1" || !reflect.DeepEqual(v4.DNS, []string{"127.0.0.1"}) || len(v4.Addresses) != 1 {
		t.Fatal(v4)
	}
	v6 := familyInfo(ports, resolv, "", true)
	var a *app
	a.testFamily(&v6, dns.TypeAAAA) // disabled must not probe anything
	if v6.Enabled || v6.Filter != "disabled" || v6.Status != "disabled" || v6.Loss != nil {
		t.Fatal(v6)
	}
	ports[1].Up = true
	routes := "00000000000000000000000000000000 00 00000000000000000000000000000000 00 fe800000000000000000000000000001 00000400 00000000 00000000 00000003 wan6\n"
	v6 = familyInfo(ports, resolv, routes, true)
	if !v6.Enabled || v6.Gateway != "fe80::1%wan6" || !reflect.DeepEqual(v6.DNS, []string{"::1"}) || len(v6.Addresses) != 2 {
		t.Fatal(v6)
	}
	for _, line := range []string{"", "n/a", "eth0 00000000 00000000 x 0 0 0 00000000"} {
		if defaultGateway(line, false) != "" || defaultGateway(line, true) != "" {
			t.Fatal(line)
		}
	}
}

func TestDiagnosticTopology(t *testing.T) {
	dir := t.TempDir()
	if portKind(dir, "") != "unknown" || portKind(dir, "mesh point") != "mesh" || portKind(dir, "managed") != "wifi" {
		t.Fatal("unsubstantiated port type")
	}
	for _, name := range []string{"device", "wireless"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "type"), []byte("1\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if portKind(dir, "") != map[string]string{"device": "wired", "wireless": "wifi"}[name] {
			t.Fatal(name)
		}
	}
	ports := []networkPort{{Name: "eth0", Kind: "wired", Up: true, Addresses: []string{"192.168.1.5/24"}}}
	activity := map[string]engine.DNSActivity{
		"192.168.1.1": {Seen: 11, Filtered: 9, Blocked: 6},
		"192.168.1.4": {Seen: 12},
		"192.168.1.5": {Seen: 15},
		"127.0.0.1":   {Seen: 42},
	}
	neighbors := "192.168.1.1 dev eth0 lladdr aa:bb:cc:dd:ee:ff REACHABLE\n192.168.1.2 dev eth0 lladdr aa:bb:cc:dd:ee:fe STALE\n192.168.1.3 dev eth0 FAILED"
	adv := `<lldp><interface name="eth0"><chassis><mgmt-ip>192.168.1.1</mgmt-ip><capability type="Bridge" enabled="on"/><capability type="Wlan" enabled="on"/></chassis></interface><interface name="eth0"><chassis><mgmt-ip>192.168.1.2</mgmt-ip><capability type="Bridge" enabled="on"/><capability type="Wlan" enabled="off"/></chassis></interface></lldp>`
	devices := networkDevices(ports, activity, neighbors, "", adv)
	if len(devices) != 3 || devices[0].Kind != "ap" || devices[0].Reachable == nil || devices[0].Blocked != 6 || devices[1].Kind != "switch" || devices[1].Filtered != 0 || devices[1].Reachable != nil || devices[2].Kind != "unknown" || devices[2].Source != "dns" {
		t.Fatal(devices)
	}
	rows := networkDevices(ports, nil, "", "192.168.1.1 0x1 0x2 aa:bb:cc:dd:ee:ff * eth0", "invalid")
	if len(rows) != 1 || rows[0].Filtered != 0 || rows[0].Reachable != nil || rows[0].Kind != "wired" {
		t.Fatal(rows)
	}
}

func TestDiagnosticICMPPermission(t *testing.T) {
	for _, ip := range []string{"192.168.1.1", "fe80::1%wan6"} {
		ms, loss := gatewayEcho(ip, func(string, string) (*icmp.PacketConn, error) { return nil, syscall.EPERM })
		if ms != nil || loss != nil {
			t.Fatal("permission denied presented as a measurement")
		}
	}
}
func TestDiagnosticLocalEcho(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1"} {
		t.Run(ip, func(t *testing.T) {
			ms, loss := gatewayEcho(ip, icmp.ListenPacket)
			if loss == nil {
				t.Skip("ICMP datagram socket unavailable")
			}
			if ms == nil || *loss != 0 {
				t.Fatal("loopback ICMP echo not received")
			}
			t.Logf("ICMP n=3 %.2f ms loss=%.1f%%", *ms, *loss)
		})
	}
}

func diagnosticFixture(t *testing.T, ip string) (*app, string) {
	t.Helper()
	a := fixture(t)
	host := net.JoinHostPort(ip, "0")
	pc, err := net.ListenPacket("udp", host)
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	srv := &dns.Server{PacketConn: pc, NotifyStartedFunc: func() { close(start) }, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		m := new(dns.Msg).SetReply(q)
		value := "A 192.0.2.2"
		if q.Question[0].Qtype == dns.TypeAAAA {
			value = "AAAA 2001:db8::2"
		}
		rr, err := dns.NewRR(q.Question[0].Name + " 30 IN " + value)
		if err != nil {
			t.Error(err)
			return
		}
		m.Answer = []dns.RR{rr}
		_ = w.WriteMsg(m)
	})}
	go func() {
		if err := srv.ActivateAndServe(); err != nil {
			t.Error(err)
		}
	}()
	<-start
	t.Cleanup(func() { _ = srv.Shutdown() })
	a.e.SetUpstream(pc.LocalAddr().String())
	listener, err := net.Listen("tcp", host)
	if err != nil {
		t.Fatal(err)
	}
	a.actual.DNS = listener.Addr().String()
	listener.Close()
	if err := a.e.Start(a.actual.DNS); err != nil {
		t.Fatal(err)
	}
	return a, pc.LocalAddr().String()
}

func TestDiagnosticRealListeners(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1"} {
		t.Run(ip, func(t *testing.T) {
			a, ref := diagnosticFixture(t, ip)
			rule := func(kind string) {
				if _, err := a.e.Action("rule", enc(object{"action": "add", "kind": kind, "domains": []string{"ad.doubleclick.net"}, "enabled": true})); err != nil {
					t.Fatal(err)
				}
			}
			rule("black")
			before := a.e.Backup()
			for _, kind := range []uint16{dns.TypeA, dns.TypeAAAA} {
				report := familyReport{Enabled: true, Filter: "unverified", Bypass: "unknown"}
				a.measureFamily(&report, kind, ref)
				if report.Filter != "verified" || report.FilterVia != a.actual.DNS || report.Bypass != "possible" || report.DNSMs == nil || report.Loss != nil {
					t.Fatal(report)
				}
				t.Logf("%s via %s, %.2f ms DNS, independent resolver mismatch observed", dns.TypeToString[kind], ip, *report.DNSMs)
				report = familyReport{Enabled: true, Filter: "unverified", Bypass: "unknown"}
				a.measureFamily(&report, kind, a.actual.DNS)
				if report.Filter != "verified" || report.Bypass != "unknown" || report.DNSMs == nil {
					t.Fatal(report)
				}
			}
			if len(a.e.DNSActivity()) != 0 || !reflect.DeepEqual(before, a.e.Backup()) {
				t.Fatal("self tests altered rules or client history")
			}
			// A normal request from the same host still counts.
			if !diagnosticAddress(diagnosticLookup(a.actual.DNS, "ad.doubleclick.net.", dns.TypeA), true) {
				t.Fatal("block failed")
			}
			for i := 0; i < 100 && len(a.e.DNSActivity()) == 0; i++ {
				time.Sleep(time.Millisecond)
			}
			row := a.e.DNSActivity()[ip]
			if row.Filtered == 0 || row.Seen == 0 || row.Blocked == 0 {
				t.Fatal(row)
			}
			rule("white")
			f := familyReport{Enabled: true, Filter: "unverified", Bypass: "unknown"}
			a.measureFamily(&f, dns.TypeA, ref)
			if f.Filter == "verified" || f.Bypass == "possible" {
				t.Fatal(f)
			}
			if !json.Valid(enc(a.networkHardware())) {
				t.Fatal("hardware json")
			}
		})
	}
}
