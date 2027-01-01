package engine

import (
	"encoding/json"
	"github.com/miekg/dns"
	"testing"
	"time"
)

func TestCustomRulesRewriteAndPriority(t *testing.T) {
	e := fresh(t)
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["safe.ads.example.org"],"enabled":true}`)
	send(t, e, "protection", `{"action":"save","custom":"||ads.example.org^\n@@||ok.ads.example.org^","services":["youtube"],"rewrites":[{"domain":"router.example.org","answer":"192.168.1.1"}]}`)
	p := e.live.Load()
	for _, c := range []struct {
		name  string
		block bool
	}{{"ads.example.org", true}, {"a.ads.example.org", true}, {"ok.ads.example.org", false}, {"safe.ads.example.org", false}, {"youtube.com", true}, {"unrelated.example.org", false}} {
		if d := p.decide(c.name, time.Now().Unix()); d.block != c.block {
			t.Fatal(c, d)
		}
	}
	q := new(dns.Msg).SetQuestion("router.example.org.", dns.TypeA)
	r := p.rewrite(q, decision{})
	if r == nil || len(r.Answer) != 1 || r.Answer[0].(*dns.A).A.String() != "192.168.1.1" {
		t.Fatal(r)
	}
	backup := e.Backup()
	if err := e.Restore(backup); err != nil {
		t.Fatal(err)
	}
	if !e.live.Load().decide("a.ads.example.org", 1).block {
		t.Fatal("restore lost custom filter")
	}
	before := e.live.Load()
	if _, err := e.Action("protection", json.RawMessage(`{"action":"save","rewrites":[{"domain":"","answer":"bad"}]}`)); err == nil || e.live.Load() != before {
		t.Fatal("invalid change published")
	}
	send(t, e, "protection", `{"action":"save","enabled":false}`)
	if e.live.Load().decide("a.ads.example.org", 1).block {
		t.Fatal("disable failed")
	}
	send(t, e, "protection", `{"action":"save","enabled":true}`)
	if !e.live.Load().decide("youtube.com", 1).block {
		t.Fatal("partial save lost services")
	}
}
