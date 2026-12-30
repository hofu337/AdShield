package netguard

import (
	"net"
	"net/netip"
	"testing"
)

func TestSelfUpstream(t *testing.T) {
	for _, s := range []string{IPv4, IPv6, "[::ffff:127.0.0.1]:5354", "127.0.0.2:53", "[0:0:0:0:0:0:0:1]:53", "[::]:53", "0.0.0.0:53", "224.0.0.1:53", "invalid"} {
		if ValidateUpstream(s) == nil {
			t.Error(s)
		}
	}
	if ValidateUpstream("192.0.2.15:53") != nil {
		t.Fatal("independent upstream blocked")
	}
	rows, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if p, err := netip.ParsePrefix(row.String()); err == nil && p.Addr().IsGlobalUnicast() && ValidateUpstream(netip.AddrPortFrom(p.Addr(), 53).String()) == nil {
			t.Fatal("local interface allowed")
		}
	}
}
func TestLocalNames(t *testing.T) {
	for _, s := range []string{"router", "a.LAN.", "printer.local", "server.home.arpa.", "ip6.arpa."} {
		if !Local(s, false) {
			t.Error(s)
		}
	}
	if Local("notlocal.example.org.", false) || !Local("normal.org.", true) {
		t.Fatal("local boundary")
	}
}
