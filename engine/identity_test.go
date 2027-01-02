package engine

import (
	"bytes"
	"net"
	"net/netip"
	"testing"

	"github.com/miekg/dns"
)

func TestLegacyAddressExceptionsCannotDisableFiltering(t *testing.T) {
	e := fresh(t)
	legacy := []byte(`{"Black":{},"White":{},"Feeds":[],"Bypass":{"ips":["192.168.4.2"],"macs":["02:00:00:00:00:01"]}}`)
	if err := e.Restore(legacy); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(e.Backup(), []byte("Bypass")) {
		t.Fatal("retired configuration retained")
	}
	for _, body := range []string{`{"action":"list"}`, `{"action":"set","ips":["192.168.4.2"],"macs":[]}`} {
		if _, err := e.Action("bypass", []byte(body)); err == nil {
			t.Fatal("removed API accepted request")
		}
	}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ads.example.net"],"enabled":true}`)
	w := &clientWriter{from: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}}
	for _, trust := range []bool{false, true} {
		e.TrustRelay(trust)
		q := new(dns.Msg).SetQuestion("ads.example.net.", dns.TypeA).SetEdns0(1232, false)
		q.IsEdns0().Option = []dns.EDNS0{
			&dns.EDNS0_SUBNET{Code: dns.EDNS0SUBNET, Address: net.ParseIP("192.168.4.2"), Family: 1, SourceNetmask: 32},
			&dns.EDNS0_LOCAL{Code: 65001, Data: []byte{2, 0, 0, 0, 0, 1}},
		}
		clean, ip := relayIdentity(q, netip.MustParseAddr("::1"), trust)
		want := "::1"
		if trust {
			want = "192.168.4.2"
		}
		if ip != want || len(clean.IsEdns0().Option) != 0 || len(q.IsEdns0().Option) != 2 {
			t.Fatal("identity or metadata sanitization changed")
		}
		e.ServeDNS(w, q)
		if w.msg == nil || len(w.msg.Answer) != 1 || w.msg.Answer[0].(*dns.A).A.String() != "0.0.0.0" {
			t.Fatal("removed exception still affects filtering")
		}
	}
}
