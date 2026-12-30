package engine

import (
	"github.com/miekg/dns"
	"net"
	"net/netip"
	"testing"
)

func TestRelayIdentityAndBypass(t *testing.T) {
	e := fresh(t)
	addr, calls := cacheUpstream(t)
	if err := e.SetUpstream(addr); err != nil {
		t.Fatal(err)
	}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ads.example.net"]}`)
	send(t, e, "bypass", `{"action":"set","ips":["192.168.4.2"],"macs":["02:00:00:00:00:01"]}`)
	if _, err := e.Action("bypass", []byte(`{"action":"set","ips":["127.0.0.1"],"macs":[]}`)); err == nil {
		t.Fatal("unsafe bypass")
	}
	saved := e.Backup()
	send(t, e, "bypass", `{"action":"set","ips":[],"macs":[]}`)
	if err := e.Restore(saved); err != nil {
		t.Fatal(err)
	}
	w := &clientWriter{from: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}}
	q := new(dns.Msg).SetQuestion("ads.example.net.", dns.TypeA).SetEdns0(1232, false)
	for i, meta := range []dns.EDNS0{
		&dns.EDNS0_SUBNET{Code: dns.EDNS0SUBNET, Address: net.ParseIP("192.168.4.2"), Family: 1, SourceNetmask: 32},
		&dns.EDNS0_LOCAL{Code: 65001, Data: []byte{2, 0, 0, 0, 0, 1}},
	} {
		q.IsEdns0().Option = []dns.EDNS0{meta}
		clean, ip, mac := relayIdentity(q, netip.MustParseAddr("::1"), true)
		if len(clean.IsEdns0().Option) != 0 || !e.live.Load().Bypass.contains(ip, mac) {
			t.Fatal("identity missing or leaked")
		}
		e.TrustRelay(false)
		e.ServeDNS(w, q)
		if calls.Load() != int32(i) {
			t.Fatal("untrusted metadata bypassed policy")
		}
		e.TrustRelay(true)
		e.ServeDNS(w, q)
		if calls.Load() != int32(i+1) {
			t.Fatal("trusted bypass ignored")
		}
	}
}
