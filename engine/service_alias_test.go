package engine

import (
	"github.com/miekg/dns"
	"testing"
)

func TestServiceAliasProtection(t *testing.T) {
	p := newPolicy()
	p.Feeds = []feed{{Enabled: true, idx: makeIndex([]string{"ads.example.net"})}}
	p.reindex()
	const alias = "store.example.org. 60 IN CNAME ads.example.net."
	const binding = "store.example.org. 60 IN HTTPS 1 ads.example.net. ipv4hint=8.8.8.8 ipv6hint=2606:4700:4700::1111"
	for _, m := range []*dns.Msg{
		chainMessage(t, dns.TypeCNAME, alias),
		chainMessage(t, dns.TypeHTTPS, binding),
		chainMessage(t, dns.TypeSVCB, "store.example.org. 60 IN CNAME edge.example.net.", "edge.example.net. 60 IN SVCB 0 ads.example.net."),
	} {
		d := p.aliasDecision(m, 1, clientRules{})
		if !d.block || d.alias != "ads.example.net" || positiveAddress(m) {
			t.Fatalf("bad evidence %+v", d)
		}
		if p.aliasDecision(m, 1, clientRules{Allow: []string{"ads.example.net"}}).block {
			t.Fatal("per-client exception")
		}
		p.White["store.example.org"] = Rule{Domain: "store.example.org", Enabled: true}
		if p.aliasDecision(m, 1, clientRules{}).block {
			t.Fatal("global exception")
		}
		delete(p.White, "store.example.org")
		m.Truncated = true
		if p.aliasDecision(m, 1, clientRules{}).block {
			t.Fatal("partial reply")
		}
	}
	for _, m := range []*dns.Msg{
		chainMessage(t, dns.TypeHTTPS, binding, "store.example.org. 60 IN HTTPS 1 ."),
		chainMessage(t, dns.TypeHTTPS, "other.example.org. 60 IN HTTPS 0 ads.example.net."),
		chainMessage(t, dns.TypeA, alias),
		chainMessage(t, dns.TypeCNAME, alias, "ads.example.net. 60 IN CNAME store.example.org."),
		chainMessage(t, dns.TypeHTTPS, alias, "ads.example.net. 60 IN HTTPS 0 login.example.org."),
	} {
		if p.aliasDecision(m, 1, clientRules{}).block {
			t.Fatal("ambiguous/ignored path", m)
		}
	}
}
