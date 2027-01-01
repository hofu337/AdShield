package engine

import (
	"github.com/miekg/dns"
	"testing"
)

func TestResolverOptions(t *testing.T) {
	e := fresh(t)
	if err := e.ConfigureResolver(ResolverOptions{MinTTL: 30, MaxTTL: 20}); err == nil || !e.resolverOptions().IPv6 {
		t.Fatal("invalid bounds accepted")
	}
	if err := e.ConfigureResolver(ResolverOptions{}); err != nil {
		t.Fatal(err)
	}
	q := new(dns.Msg).SetQuestion("example.org.", dns.TypeAAAA)
	r, code := e.forward(q, false, "a", "")
	if code != "" || r == nil || r.Rcode != dns.RcodeSuccess || len(r.Answer) > 0 {
		t.Fatal(code, r)
	}
	q.Question[0].Qtype = dns.TypeA
	if _, code = e.forward(q, false, "a", ""); code != "NO_UPSTREAM" {
		t.Fatal(code)
	}
}
