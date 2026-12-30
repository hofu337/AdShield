package engine

import (
	"net"
	"slices"
	"strings"
	"testing"
	"time"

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
	p := newPolicy()
	p.Feeds = []feed{{Enabled: true, idx: makeIndex([]string{"ads.example.com", "tracker.example.net"})}}
	p.reindex()
	good := chainMessage(t, dns.TypeA, ip, strings.ToUpper(last), first)
	d := p.aliasDecision(good, 1, clientRules{})
	if !d.block || !d.trusted || d.alias != "ads.example.com" {
		t.Fatalf("missed out-of-order CNAME records: %+v", d)
	}
	for _, name := range []string{"store.example.org", "tracker.example.net", "ads.example.com"} {
		p.White[name] = Rule{Domain: name, Enabled: true, Expires: 2}
		if p.aliasDecision(good, 1, clientRules{}).block || !p.aliasDecision(good, 2, clientRules{}).block {
			t.Fatal("allow precedence/expiry", name)
		}
		delete(p.White, name)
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
		if positiveAddress(m) || p.aliasDecision(m, 1, clientRules{}).block {
			t.Fatal("invalid chain became evidence", m)
		}
	}
	single := chainMessage(t, dns.TypeA, first, "tracker.example.net. 10 IN A 1.1.1.1")
	if hit := p.aliasDecision(single, 1, clientRules{}); !hit.block || hit.trusted || hit.alias != "tracker.example.net" {
		t.Fatal("single-source block must not become learned evidence", hit)
	}
	for _, m := range []*dns.Msg{
		chainMessage(t, dns.TypeA, last, ip, "store.example.org. 10 IN A 1.1.1.1"), // disconnected
		chainMessage(t, dns.TypeA, first, last, "ads.example.com. 10 IN CNAME login.example.net.", "login.example.net. 10 IN A 1.1.1.1"),
	} {
		if !positiveAddress(m) || p.aliasDecision(m, 1, clientRules{}).block {
			t.Fatal("blocked an exempt response", m)
		}
	}
	good.Truncated = true
	if p.aliasDecision(good, 1, clientRules{}).block {
		t.Fatal("truncated response")
	}
	good.Truncated = false
	good.Rcode = dns.RcodeNameError
	if p.aliasDecision(good, 1, clientRules{}).block {
		t.Fatal("NXDOMAIN")
	}
}

func TestAliasLoopback(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		if strings.Contains(err.Error(), "operation not permitted") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	ready := make(chan struct{})
	upstream := &dns.Server{PacketConn: pc, NotifyStartedFunc: func() { close(ready) }, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		m := new(dns.Msg).SetReply(q)
		row, _ := dns.NewRR("store.example.org. 5 IN CNAME ads.example.com.")
		addr, _ := dns.NewRR("ads.example.com. 5 IN AAAA 2606:4700:4700::1111")
		m.Answer = []dns.RR{row, addr}
		_ = w.WriteMsg(m)
	})}
	go func() { _ = upstream.ActivateAndServe() }()
	defer upstream.Shutdown()
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("upstream startup")
	}
	e := fresh(t)
	e.SetUpstream(pc.LocalAddr().String())
	if err := e.startAt("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "source", "ads.example.com")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	query := func(block bool) {
		t.Helper()
		q := new(dns.Msg).SetQuestion("store.example.org.", dns.TypeAAAA)
		m, _, err := new(dns.Client).Exchange(q, e.servers[0].PacketConn.LocalAddr().String())
		if err != nil || len(m.Answer) == 0 {
			t.Fatal(err, m)
		}
		if blocked := len(m.Answer) == 1 && m.Answer[0].(*dns.AAAA).AAAA.IsUnspecified(); blocked != block {
			t.Fatal(m)
		}
	}
	query(true)
	deadline := time.Now().Add(time.Second)
	for len(e.live.Load().Black) == 0 && time.Now().Before(deadline) {
		e.flushLearned()
		time.Sleep(time.Millisecond)
	}
	p = e.live.Load()
	if len(p.Black) != 1 || p.Black["ads.example.com"].Source != "subscription" || p.decide("store.example.org", 1).block {
		t.Fatal("learned original or skipped verified target", p.Black)
	}
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["store.example.org"]}`)
	query(false)
	send(t, e, "rule", `{"kind":"white","action":"delete","domains":["store.example.org"]}`)
	send(t, e, "pause", `{"seconds":60}`)
	query(false)
	send(t, e, "pause", `{"seconds":0}`)
	send(t, e, "subscription", `{"action":"delete","id":"source"}`)
	query(false)
	if len(e.live.Load().Black) != 0 {
		t.Fatal("stale subscription evidence")
	}
}

func TestAdviceRechecksRules(t *testing.T) {
	e := fresh(t)
	got := make(chan []string, 1)
	e.SetAdvisor(func(names []string) string { got <- names; return "" })
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["ads.example.org"]}`)
	e.advice <- []string{"ads.example.org", "ads.example.com", "ads.private.local"}
	select {
	case names := <-got:
		if !slices.Equal(names, []string{"ads.example.com"}) {
			t.Fatal(names)
		}
	case <-time.After(time.Second):
		t.Fatal("advisor timeout")
	}
}

func TestSubscriptionRetry(t *testing.T) {
	var s retryState
	now := time.Now()
	for _, want := range []time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour, 24 * time.Hour} {
		s = s.failed(now)
		if s.next.Sub(now) != want {
			t.Fatal(s)
		}
	}
	e := &Engine{progress: map[string]string{}, retries: map[string]retryState{"source": s}, updates: make(chan string, 1)}
	p := newPolicy()
	p.Feeds = []feed{{ID: "source", Enabled: true}}
	e.live.Store(p)
	e.due()
	if len(e.updates) != 0 {
		t.Fatal("retried too early")
	}
	e.retries["source"] = retryState{next: now.Add(-time.Second)}
	e.due()
	if len(e.updates) != 1 || <-e.updates != "source" {
		t.Fatal("missing retry")
	}
	e.due()
	if len(e.updates) != 0 {
		t.Fatal("duplicate update queued")
	}
}

func TestAliasLearnsVerifiedTargetOnly(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "source", "ads.example.com")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	m := chainMessage(t, dns.TypeA, "store.example.org. 60 IN CNAME ads.example.com.", "ads.example.com. 60 IN A 8.8.8.8")
	now := time.Now()
	e.account(now, "127.0.0.1", "store.example.org", true, p.aliasDecision(m, now.Unix(), clientRules{}), "")
	e.flushLearned()
	p = e.live.Load()
	if len(p.Black) != 1 || p.Black["ads.example.com"].Source != "subscription" || p.decide("store.example.org", 1).block {
		t.Fatal("learned original or skipped target", p.Black)
	}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["manual.example.org"]}`)
	send(t, e, "subscription", `{"action":"delete","id":"source"}`)
	p = e.live.Load()
	if len(p.Black) != 1 || p.Black["manual.example.org"].Source != "manual" || p.aliasDecision(m, now.Unix(), clientRules{}).block {
		t.Fatal("stale learned rule or missing manual rule", p.Black)
	}
}

func TestConditionalRefreshHints(t *testing.T) {
	now := time.Now().Unix()
	e := &Engine{limit: 100, progress: map[string]string{}, updates: make(chan string, 4), recent: map[string]observationStamp{}}
	p := newPolicy()
	p.Feeds = []feed{
		{ID: "recent", Enabled: true, Updated: now - 1800, idx: new(index)},
		{ID: "old", Enabled: true, Updated: now - 5*3600, idx: new(index)},
		{ID: "off", Updated: now - 15*3600, idx: new(index)},
	}
	e.live.Store(p)
	e.due()
	if len(e.updates) != 0 {
		t.Fatal("premature update")
	}
	e.capture(now, "192.168.1.21", "ads123.example.org", decision{})
	if !e.refreshHint.Load() || len(e.learn) > 0 || len(e.updates) > 0 {
		t.Fatal("unknown candidate triggered blocking or synchronous work")
	}
	e.low = true
	e.due()
	if len(e.updates) != 0 {
		t.Fatal("ignored low-memory schedule")
	}
	e.low = false
	if err := e.observation(request{Action: "mark"}); err != nil {
		t.Fatal(err)
	}
	e.due()
	if len(e.updates) != 1 || <-e.updates != "old" {
		t.Fatal("failed to queue only eligible feed")
	}
	e.due()
	if len(e.updates) != 0 {
		t.Fatal("repeat hint")
	}
}

func TestIndependentStrategyLimits(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{{ID: "one", Enabled: true, idx: makeIndex([]string{"adbroker.example.org", "adbroker.com"})}}
	p.reindex()
	e.live.Store(p)
	if p.decide("adbroker.example.org", 1).trusted {
		t.Fatal("unexpected built-in evidence")
	}
	e.SetPolicyData("recognition", []string{"adbroker"}, 0)
	e.SetPolicyData("ai", nil, 1)
	p = e.live.Load()
	if !p.decide("adbroker.example.org", 1).trusted || p.decide("adbroker.com", 1).trusted || p.decide("adbroker.unlisted.org", 1).block {
		t.Fatal("unverified evidence")
	}
	e.mu.Lock()
	for _, n := range []string{"ads.example.com", "ads.example.org"} {
		e.capture(time.Now().Unix(), "10.0.0.2", n, decision{})
	}
	size := len(e.observe.candidates)
	e.mu.Unlock()
	if size != 1 {
		t.Fatal("model advice budget", size)
	}
	e.SetPolicyData("recognition", nil, 0)
	if e.live.Load().decide("adbroker.example.org", 1).trusted {
		t.Fatal("policy rollback failed")
	}
}

func TestReachableIntermediateAndAttribution(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "wildcard", "||beacon.example.net^\n@@||exempt.example.net^")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	const first = "store.example.org. 60 IN CNAME cdn.beacon.example.net."
	for _, name := range []string{"ordinary.example.net", "exempt.example.net"} {
		m := chainMessage(t, dns.TypeAAAA, first, "cdn.beacon.example.net. 60 IN CNAME "+name+".", name+". 60 IN AAAA 2606:4700:4700::1111")
		d := p.aliasDecision(m, 1, clientRules{})
		if name == "exempt.example.net" {
			if d.block {
				t.Fatal("later exception lost")
			}
			continue
		}
		if !d.block || d.trusted || d.alias != "cdn.beacon.example.net" {
			t.Fatal(d)
		}
		e.account(time.Now(), "127.0.0.1", "store.example.org", true, d, "")
		logs := send(t, e, "logs", `{"category":"block","search":"beacon"}`).(map[string]any)["items"].([]entry)
		if len(logs) != 1 || logs[0].Domain != "store.example.org" || logs[0].Alias != d.alias || logs[0].Source != "wildcard" {
			t.Fatal(logs)
		}
	}
}
