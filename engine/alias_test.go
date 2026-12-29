package engine

import (
	"strings"
	"testing"

	"github.com/miekg/dns"
)

func chainMessage(t *testing.T, qtype uint16, rows ...string) *dns.Msg {
	t.Helper()
	m := new(dns.Msg).SetQuestion("store.example.org.", qtype)
	m.Response = true
	for _, row := range rows {
		rr, err := dns.NewRR(row)
		if err != nil {
			t.Fatal(err)
		}
		m.Answer = append(m.Answer, rr)
	}
	return m
}

func TestAliasChainValidation(t *testing.T) {
	const (
		first = "store.example.org. 60 IN CNAME tracker.example.net."
		last  = "tracker.example.net. 60 IN CNAME ads.example.com."
		ip    = "ads.example.com. 60 IN A 8.8.8.8"
	)
	e := fresh(t)
	installLocal(t, e, "other.test", "ads.example.com")
	p := e.live.Load()
	good := chainMessage(t, dns.TypeA, ip, strings.ToUpper(last), first)
	if p.aliasDecision(good) != localBlock {
		t.Fatal("CNAME did not match")
	}
	for _, name := range []string{"store.example.org", "tracker.example.net", "ads.example.com"} {
		installLocal(t, e, name, "ads.example.com")
		if e.live.Load().aliasDecision(good) != localAllow {
			t.Fatal("allow", name)
		}
	}
	for _, m := range []*dns.Msg{
		chainMessage(t, dns.TypeA, first, last),
		chainMessage(t, dns.TypeA, first, last, ip, "store.example.org. 10 IN A 1.1.1.1"),
		chainMessage(t, dns.TypeA, first, last, ip, "tracker.example.net. 10 IN CNAME elsewhere.example.com."),
		chainMessage(t, dns.TypeA, first, last, "ads.example.com. 60 IN CNAME store.example.org."),
		chainMessage(t, dns.TypeA, first, last, "ads.example.com. 60 IN A 10.0.0.1"),
		chainMessage(t, dns.TypeA, first, last, "ads.example.com. 60 IN A 198.18.0.82"),
		chainMessage(t, dns.TypeAAAA, first, last, ip),
	} {
		if p.aliasDecision(m) != 0 {
			t.Fatal("invalid chain became evidence", m)
		}
	}
}
