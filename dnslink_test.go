package main

import (
	"net/netip"
	"slices"
	"strings"
	"testing"
)

func TestLinkFamilyMatrix(t *testing.T) {
	v4, v6 := "127.0.0.1", "::1"
	report := func(lo, lan string) string {
		var s string
		for _, proto := range []string{"tcp", "udp"} {
			for _, ip := range []string{lo, lan} {
				s += proto + " 0 0 " + ip + ":53 *:* 33/dnsmasq\n"
			}
			s += proto + " 0 0 " + lo + ":5354 *:* 44/adshield\n"
		}
		return s
	}
	a, b := report(v4, "10.0.0.1"), report(v6, "fd92::1")
	for _, c := range []struct {
		raw               string
		families, targets int
	}{
		{a, 1, 1}, {b, 1, 1}, {a + b, 2, 2}, {strings.Replace(a, "44/adshield", "44/other", 1), 1, 0},
		{strings.ReplaceAll(b, "33/dnsmasq", "33/other"), 0, 0},
		{strings.ReplaceAll(b, "fd92::1", "fe80::1"), 0, 0},
	} {
		families, targets := listening(c.raw)
		if len(families) != c.families || len(targets) != c.targets {
			t.Fatal(families, targets)
		}
		for _, target := range targets {
			if target != "127.0.0.1#5354" && target != "::1#5354" {
				t.Fatal(target)
			}
		}
	}
}
func TestLinkRejectResolverLoops(t *testing.T) {
	raw := "nameserver " + strings.Join([]string{"127.0.0.1", "::1", "::ffff:127.0.0.1", "fe80::1%eth0", "192.168.2.1", "0.0.0.0", "224.1.1.1", "192.168.2.2", "192.168.2.2", "fd00::53"}, "\nnameserver ")
	out := candidates(raw, map[netip.Addr]bool{netip.MustParseAddr("192.168.2.1"): true})
	if !slices.Equal(out, []string{"192.168.2.2:53", "[fd00::53]:53"}) {
		t.Fatal(out)
	}
	for _, s := range []string{"server=127.0.0.1#5354", "server=::1#5354", "no-resolv", "port=54", "conf-file=/other", "server=/domain/10.1.1.1", "resolv-file=/etc/resolv.conf", "servers-file=/tmp/other"} {
		if configRisk(s) == "" {
			t.Fatal(s)
		}
	}
	if configRisk("# server=127.0.0.1#5354\nresolv-file="+resolvers) != "" {
		t.Fatal("default config")
	}
}
func TestLinkRequiresExplicitConsent(t *testing.T) {
	a := new(app)
	for _, req := range []string{`{}`, `{"action":"undo"}`, `{"action":"apply","confirm":true}`, `{"action":"apply","token":"` + strings.Repeat("a", 64) + `"}`, `{"action":"exec","confirm":true}`} {
		if _, err := a.dnsLink([]byte(req)); err != bad {
			t.Fatal(req)
		}
	}
}

func TestRedirectRisk(t *testing.T) {
	for _, line := range []string{
		"udp dport 53 redirect to :7874", "tcp dport 5354 counter dnat ip6 to [fd00::7]:53",
		"meta l4proto { tcp, udp } th dport { 22, 53, 80 } tproxy to :1234",
		"udp dport 50-60 counter packets 1 bytes 99 redirect to :5353",
	} {
		if !redirectsDNS(line) {
			t.Fatal(line)
		}
	}
	for _, line := range []string{"udp sport 53 redirect to :5354", "udp dport 5353 redirect to :53", "udp dport 53 accept", "udp dport 53 accept comment \" redirect to :53\"", "udp dport { 80, 443 } dnat to 10.0.0.1:53"} {
		if redirectsDNS(line) {
			t.Fatal(line)
		}
	}
	for _, line := range []string{"dhcp-option=tag:guest,6,10.0.0.1", "dhcp-option-force=option:dns-server,8.8.8.8", "dhcp-option=option6:dns-server,[fd01::1]"} {
		if configRisk(line) != "bypass" {
			t.Fatal(line)
		}
	}
	if configRisk("dhcp-option=tag:guest,3,10.0.0.1") != "" {
		t.Fatal("gateway mistaken for resolver")
	}
}
