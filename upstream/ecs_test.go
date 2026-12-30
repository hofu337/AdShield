package upstream

import (
	"github.com/miekg/dns"
	"net"
	"net/netip"
	"testing"
)

func subnetQuery(ip string, bits uint8) *dns.Msg {
	q := new(dns.Msg).SetQuestion("cdn.example.", dns.TypeA).SetEdns0(1232, false)
	s := &dns.EDNS0_SUBNET{Code: dns.EDNS0SUBNET, Family: 2, SourceNetmask: bits, Address: net.ParseIP(ip)}
	if s.Address.To4() != nil {
		s.Family = 1
	}
	q.IsEdns0().Option = []dns.EDNS0{s}
	return q
}
func TestPublicECS(t *testing.T) {
	for _, tc := range []struct {
		ip   string
		bits uint8
		want string
	}{
		{"8.8.8.129", 32, "8.8.8.0/24"}, {"8.8.8.129", 16, "8.8.0.0/16"},
		{"2606:4700:4700:12ab::1111", 96, "2606:4700:4700:1200::/56"},
		{"2606:4700:4700:12ab::1111", 32, "2606:4700::/32"},
		{"10.9.2.1", 32, ""}, {"127.1.2.3", 32, ""}, {"192.168.1.3", 32, ""}, {"100.65.0.1", 24, ""},
		{"100.127.255.255", 32, ""}, {"::1", 128, ""}, {"fd01::1", 64, ""}, {"fe80::1", 128, ""},
		{"8.8.8.8", 0, ""}, {"8.8.8.8", 33, ""}, {"ff02::1", 64, ""},
	} {
		q := subnetQuery(tc.ip, tc.bits)
		if got := ECSKey(q); got != tc.want {
			t.Errorf("%s: got %q want %q", tc.ip, got, tc.want)
		}
		out := q.Copy()
		replaceECS(out, queryPrefix(q))
		if got := ECSKey(out); got != tc.want || tc.want == "" && len(out.IsEdns0().Option) != 0 {
			t.Error(out)
		}
		if src := q.IsEdns0().Option[0].(*dns.EDNS0_SUBNET); !src.Address.Equal(net.ParseIP(tc.ip)) || src.SourceNetmask != tc.bits {
			t.Fatal("mutation")
		}
	}
}
func TestECSScopeAndEcho(t *testing.T) {
	q := subnetQuery("8.8.8.8", 32)
	opt := q.IsEdns0()
	opt.Option = append(opt.Option, &dns.EDNS0_NSID{Code: dns.EDNS0NSID})
	p := queryPrefix(q)
	reply := q.Copy()
	replaceECS(reply, p)
	if consumeECS(reply, netip.Prefix{}) || consumeECS(reply, netip.MustParsePrefix("8.8.9.0/24")) {
		t.Fatal("unexpected echo accepted")
	}
	if !consumeECS(reply, p) || len(reply.IsEdns0().Option) != 1 || reply.IsEdns0().Option[0].Option() != dns.EDNS0NSID {
		t.Fatal("did not strip only ECS")
	}
	opt.Option = append(opt.Option, opt.Option[0])
	if ECSKey(q) != "" {
		t.Fatal("ambiguous ECS")
	}
	replaceECS(q, queryPrefix(q))
	if len(opt.Option) != 1 {
		t.Fatal("duplicate ECS left")
	}
	q = subnetQuery("8.8.8.8", 24)
	q.IsEdns0().Option[0].(*dns.EDNS0_SUBNET).SourceScope = 1
	if ECSKey(q) != "" {
		t.Fatal("nonzero query scope accepted")
	}
}
