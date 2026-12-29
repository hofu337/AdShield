package engine

import (
	"encoding/json"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
)

type clientWriter struct {
	dns.ResponseWriter
	from net.Addr
	msg  *dns.Msg
}

func (w *clientWriter) RemoteAddr() net.Addr      { return w.from }
func (w *clientWriter) WriteMsg(m *dns.Msg) error { w.msg = m; return nil }

func TestClientOverrides(t *testing.T) {
	e := fresh(t)
	send(t, e, "rule", `{"action":"add","kind":"white","domains":["pay.test"],"subdomains":true}`)
	send(t, e, "rule", `{"action":"add","kind":"black","domains":["site.test"],"subdomains":true}`)
	send(t, e, "clientRules", `{"action":"add","device":"192.168.1.21","allow":["content.site.test","foo.test"],"deny":["FOO.TEST.","banner.test","banner.test","sub.pay.test"]}`)
	send(t, e, "clientRules", `{"action":"add","device":"fd00:1::c","deny":["banner.test"]}`)
	p := e.live.Load()
	c := p.Clients["192.168.1.21"]
	if len(c.Deny) != 2 || p.clientDecision("sub.pay.test", 1, c).block || p.clientDecision("content.site.test", 1, c).block || p.clientDecision("x.banner.test", 1, c).block || !p.clientDecision("content.site.test", 1, clientRules{}).block || p.clientDecision("banner.test", 1, clientRules{}).block {
		t.Fatal("scope/allow precedence", c)
	}
	chain := chainMessage(t, dns.TypeA, "store.example.org. 60 IN CNAME banner.test.", "banner.test. 60 IN A 8.8.8.8")
	if d := p.aliasDecision(chain, 1, c); !d.block || !d.scoped {
		t.Fatal("scoped CNAME", d)
	}
	if p.aliasDecision(chain, 1, clientRules{Allow: []string{"store.example.org"}, Deny: []string{"banner.test"}}).block {
		t.Fatal("scoped allow lost")
	}
	for _, ip := range []string{"192.168.1.21", "fd00:1::c"} {
		for _, qt := range []uint16{dns.TypeA, dns.TypeAAAA} {
			w := &clientWriter{from: &net.UDPAddr{IP: net.ParseIP(ip), Port: 2000}}
			e.ServeDNS(w, new(dns.Msg).SetQuestion("banner.test.", qt))
			if w.msg == nil || len(w.msg.Answer) != 1 || !(strings.HasSuffix(w.msg.Answer[0].String(), "0.0.0.0") || strings.HasSuffix(w.msg.Answer[0].String(), "::")) {
				t.Fatal(w.msg)
			}
		}
	}
	e.flushLearned()
	if len(e.live.Load().Black) != 1 || len(e.live.Load().White) != 1 {
		t.Fatal("global rule polluted")
	}
	snap := e.Backup()
	send(t, e, "clientRules", `{"action":"edit","device":"192.168.1.21","allow":["banner.test"]}`)
	send(t, e, "clientRules", `{"action":"remove","device":"fd00:1::c"}`)
	if len(p.Clients) != 2 || !p.clientDecision("banner.test", 1, p.Clients["192.168.1.21"]).block {
		t.Fatal("mutated snapshot")
	}
	if e.Restore(snap) != nil || len(e.live.Load().Clients) != 2 {
		t.Fatal("lost client overrides")
	}
	send(t, e, "pause", `{"device":"192.168.1.21","seconds":60}`)
	if e.filterClient("192.168.1.21", false, time.Now().Unix()) {
		t.Fatal("client pause lost")
	}
}
func TestClientValidation(t *testing.T) {
	e := fresh(t)
	for _, ip := range []string{"", "::1", "8.8.8.8", "192.168.4.0/24", "localhost", "fe80::1%eth0"} {
		b, _ := json.Marshal(map[string]any{"action": "add", "device": ip, "deny": []string{"example.org"}})
		if _, err := e.Action("clientRules", b); err == nil {
			t.Fatal("unsafe address", ip)
		}
	}
	for _, s := range []string{`{"action":"add","device":"10.0.0.1"}`, `{"action":"add","device":"10.0.0.1","allow":["com"]}`, `{"action":"edit","device":"10.0.0.1","deny":["foo.test"]}`} {
		if _, err := e.Action("clientRules", json.RawMessage(s)); err == nil {
			t.Fatal("unsafe edit", s)
		}
	}
	b := e.Backup()
	var p policy
	if json.Unmarshal(b, &p) != nil {
		t.Fatal()
	}
	p.Clients = map[string]clientRules{"10.0.0.1": {Allow: []string{"example.org"}, Deny: []string{"example.org"}}}
	bad, _ := json.Marshal(p)
	if e.Restore(bad) == nil || string(e.Backup()) != string(b) {
		t.Fatal("partial or unsafe restore")
	}
}
