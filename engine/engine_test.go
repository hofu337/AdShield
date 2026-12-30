package engine

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func fresh(t *testing.T) *Engine {
	t.Helper()
	e, err := New(t.TempDir(), "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	p := e.live.Load().clone()
	p.Feeds = nil
	e.live.Store(p)
	return e
}
func send(t *testing.T, e *Engine, op, input string) any {
	t.Helper()
	out, err := e.Action(op, json.RawMessage(input))
	if err != nil {
		t.Fatal(op, err)
	}
	return out
}
func TestRules(t *testing.T) {
	e := fresh(t)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["exact.test","EXACT.test."],"enabled":true}`)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["tree.test"],"enabled":true,"subdomains":true}`)
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["allow.tree.test","exact.test"],"expires":4500000000,"enabled":true}`)
	p := e.live.Load()
	if len(p.Black) != 2 || len(p.White) != 2 {
		t.Fatal(p)
	}
	for _, c := range []struct {
		name  string
		when  int64
		block bool
	}{
		{"child.exact.test", 4500000001, false}, {"exact.test", 1, false}, {"exact.test", 4500000000, true},
		{"tree.test", 1, true}, {"a.tree.test", 1, true}, {"a.tree.test.not", 1, false}, {"allow.tree.test", 1, false}, {"allow.tree.test", 4500000001, true},
	} {
		if p.decide(c.name, c.when).block != c.block {
			t.Error(c)
		}
	}
}
func TestActionsAndAtomicity(t *testing.T) {
	e := fresh(t)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["exact.test"],"enabled":true}`)
	b := e.Backup()
	for _, bad := range []string{
		`{"kind":"black","action":"add","domains":["good.test","*.bad.test"]}`,
		`{"kind":"black","action":"bogus","domains":["x.test"]}`,
		`{"kind":"white","action":"add","domains":["x.test"],"expires":1}`,
		`{"kind":"white","action":"toggle","domains":["x.test"]}`,
	} {
		if _, err := e.Action("rule", []byte(bad)); err == nil || string(e.Backup()) != string(b) {
			t.Fatal("atomicity", bad)
		}
	}
	send(t, e, "rule", `{"kind":"black","action":"edit","old":"exact.test","domains":["edit.test"],"enabled":true}`)
	send(t, e, "rule", `{"kind":"black","action":"toggle","domains":["edit.test"],"enabled":false}`)
	if e.live.Load().decide("edit.test", 1).block {
		t.Fatal("toggle")
	}
	send(t, e, "rule", `{"kind":"black","action":"delete","domains":["edit.test"]}`)
	if len(e.live.Load().Black) != 0 {
		t.Fatal("delete")
	}
	if e.Restore(b) != nil || string(e.Backup()) != string(b) {
		t.Fatal("restore")
	}
	if e.Restore([]byte("{}")) == nil || string(e.Backup()) != string(b) {
		t.Fatal("invalid restore")
	}
	e.Close()
	e2, err := New(e.dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	if !e2.live.Load().decide("exact.test", 1).block {
		t.Fatal("lost rule")
	}
}
func TestObserverEvidenceAndUndo(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{{Enabled: true, idx: makeIndex([]string{"ads.domain.test", "login.domain.test", "foo.domain.test", "video.domain.test"})}}
	p.reindex()
	e.live.Store(p)
	now := time.Now()
	for _, n := range []string{"ads.domain.test", "login.domain.test", "unknown.test", "accounts.google.com", "foo.domain.test", "ads.domain.test", "video.domain.test"} {
		d := p.decide(n, now.Unix())
		if d.block != (n == "ads.domain.test" || n == "foo.domain.test") {
			t.Fatal("protection", n)
		}
		e.account(now, "192.168.7.7", n, true, d, "")
	}
	e.flushLearned()
	live := e.live.Load()
	if len(live.Black) != 1 || len(live.White) != 1 || live.Black["ads.domain.test"].Subdomains || live.White["accounts.google.com"].Source != "protected" {
		t.Fatal("incorrect automatic rule")
	}
	b := e.summary().(map[string]any)["observe"].(batch)
	if b.AddedWhite != 1 || b.AddedBlack != 1 || b.Duplicates != 1 || b.Pending != 3 {
		t.Fatal(b)
	}
	send(t, e, "observe", `{"action":"undo"}`)
	if p := e.live.Load(); len(p.Black)+len(p.White) != 0 {
		t.Fatal("undo")
	}
}
func TestObserverTime(t *testing.T) {
	e := fresh(t)
	e.mu.Lock()
	defer e.mu.Unlock()
	n := time.Now().Unix()
	e.capture(n, "127.0.0.1", "ads.site.test", decision{})
	e.capture(n+59, "127.0.0.1", "ads.site.test", decision{})
	e.capture(n+59, "127.0.0.1", "admin.site.test", decision{hit: "manual"})
	e.tickLocked(n + 60)
	if e.observe.Active || e.observe.Last != n || e.observe.seen != nil {
		t.Fatal("idle timeout")
	}
	for i := 0; i < 600; i += 50 {
		e.capture(n+61+int64(i), "127.0.0.1", fmt.Sprintf("test%d.site.test", i), decision{})
	}
	e.tickLocked(n + 661)
	if e.observe.Active {
		t.Fatal("batch timeout")
	}
}
func TestAdvice(t *testing.T) {
	e := fresh(t)
	got := make(chan []string, 1)
	e.SetAdvisor(func(in []string) string { got <- in; return "ad" })
	for _, name := range []string{"ads.example.com", "private.local", "pay.test", "login.example.com", "ads.home.arpa", "candidate.test"} {
		e.account(time.Now(), "127.0.0.1", name, true, decision{}, "")
	}
	send(t, e, "observe", `{"action":"stop"}`)
	select {
	case names := <-got:
		if !slices.Equal(names, []string{"ads.example.com"}) {
			t.Fatal(names)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
	if len(e.live.Load().Black) != 0 {
		t.Fatal("AI created a rule")
	}
}
func TestFeedSecurityAndCache(t *testing.T) {
	e := fresh(t)
	for _, ip := range []string{"127.0.0.1", "169.254.169.254", "10.0.0.2", "192.168.30.3", "100.64.0.1", "::1", "fc00::1", "::ffff:127.0.0.1", "64:ff9b::a00:1"} {
		if public(netip.MustParseAddr(ip)) {
			t.Fatal(ip)
		}
	}
	for _, u := range []string{"http://example.org/", "https://user:pass@host.com/", "https://localhost:8080", "file:///tmp/file", "https://[::1]/"} {
		if validFeed("test", u) {
			t.Fatal(u)
		}
	}
	if !validFeed("test", awa) || !validFeed("test", hgz) {
		t.Fatal("default urls")
	}
	b := []byte("ads.site.test")
	f := defaults()[0]
	f.Digest = fmt.Sprintf("%x", sha256.Sum256(b))
	path := filepath.Join(e.dir, "feed-"+f.Digest+".txt")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	if e.loadFeed(&f) != nil || f.Count != 1 {
		t.Fatal("cache")
	}
	if err := os.WriteFile(path, []byte("unrelated.host.test"), 0600); err != nil {
		t.Fatal(err)
	}
	if e.loadFeed(&f) == nil || !f.idx.has(string(b), fnv40(string(b))) {
		t.Fatal("bad file replaced good index")
	}
}
func TestStatsAndLogs(t *testing.T) {
	e := fresh(t)
	e.Configure("", 100)
	for i := 0; i < 120; i++ {
		e.Log("config", fmt.Sprint(i))
	}
	logs := send(t, e, "logs", `{"category":"config"}`).(map[string]any)["items"].([]entry)
	if len(logs) != 100 || logs[99].Message != "20" || logs[0].Message != "119" {
		t.Fatal("ring")
	}
	send(t, e, "clearLogs", "{}")
	if len(e.log) > 0 {
		t.Fatal("logs")
	}
	e.account(time.Now(), "127.0.0.1", "ads.test.cn", true, decision{block: true}, "")
	send(t, e, "browserHit", `{"count":5,"device":"127.0.0.1"}`)
	for _, period := range []string{"live", "24h", "7d", "30d"} {
		out := send(t, e, "trend", fmt.Sprintf(`{"period":"%s","device":"127.0.0.1","region":"all"}`, period)).(map[string]any)["points"].([]point)
		var a, b uint64
		for _, p := range out {
			a += p.DNS
			b += p.Browser
		}
		if a != 1 || b != 5 {
			t.Fatal("trend", a, b)
		}
	}
	e.Close()
	e2, err := New(e.dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	s := e2.summary().(map[string]any)
	if s["total"] != uint64(1) || s["browser"] != uint64(5) {
		t.Fatal("persistence")
	}
}
func TestConcurrentUpdates(t *testing.T) {
	e := fresh(t)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				d := e.live.Load().decide("ads.test", time.Now().Unix())
				e.account(time.Now(), "127.0.0.1", "ads.test", true, d, "")
				_ = e.summary()
			}
		}()
	}
	for i := 0; i < 3; i++ {
		send(t, e, "rule", `{"kind":"black","action":"add","domains":["ads.test"],"enabled":true}`)
		send(t, e, "rule", `{"kind":"black","action":"undo"}`)
	}
	wg.Wait()
	if e.summary().(map[string]any)["requests"] != uint64(800) {
		t.Fatal("requests")
	}
}
func TestLoopback(t *testing.T) {
	// Real UDP and TCP listeners on kernel-assigned loopback ports. The outer
	// worker forwards to an independent DNS sinkhole only for allow exceptions.
	upstream := fresh(t)
	if err := upstream.startAt("127.0.0.1:0"); err != nil {
		if strings.Contains(err.Error(), "operation not permitted") {
			t.Skipf("loopback restricted: %v", err)
		}
		t.Fatal(err)
	}
	send(t, upstream, "rule", `{"kind":"black","action":"add","domains":["pass.test"],"enabled":true}`)
	e := fresh(t)
	e.SetUpstream(upstream.servers[0].PacketConn.LocalAddr().String())
	if err := e.startAt("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	if !e.Running() {
		t.Fatal("not running")
	}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["block.test","pass.test"],"enabled":true}`)
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["pass.test"],"enabled":true}`)
	for _, network := range []string{"udp", "tcp"} {
		for _, qtype := range []uint16{dns.TypeA, dns.TypeAAAA, dns.TypeHTTPS} {
			for _, domain := range []string{"block.test.", "pass.test."} {
				q := new(dns.Msg).SetQuestion(domain, qtype)
				c := dns.Client{Net: network, Timeout: time.Second}
				reply, _, err := c.Exchange(q, e.servers[0].PacketConn.LocalAddr().String())
				if err != nil || reply.Id != q.Id || reply.Rcode != 0 {
					t.Fatal(network, domain, reply, err)
				}
				switch qtype {
				case dns.TypeA:
					if len(reply.Answer) != 1 || !reply.Answer[0].(*dns.A).A.IsUnspecified() {
						t.Fatal(reply)
					}
				case dns.TypeAAAA:
					if len(reply.Answer) != 1 || !reply.Answer[0].(*dns.AAAA).AAAA.IsUnspecified() {
						t.Fatal(reply)
					}
				case dns.TypeHTTPS:
					if len(reply.Answer) != 0 {
						t.Fatal(reply)
					}
				}
			}
		}
	}
	e.Close()
	upstream.Close()
	for _, s := range []*Engine{e, upstream} {
		if s.stats.Total != 6 {
			t.Fatal(s.stats)
		}
	}
}

// Opt-in only. No routine test sends requests to the Internet.
func TestLiveHTTPS(t *testing.T) {
	if os.Getenv("ADSHIELD_ALLOW_HTTP") != "1" {
		t.Skip("set ADSHIELD_ALLOW_HTTP=1 to verify default HTTPS feeds")
	}
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = defaults()
	for i := range p.Feeds {
		p.Feeds[i].Enabled = true // Opt in to testing optional sources too.
		p.Feeds[i].Updated = time.Now().Unix()
	}
	e.live.Store(p)
	for _, f := range p.Feeds {
		if !e.schedule(f.ID) {
			t.Fatal(f.ID, "schedule")
		}
	}
	deadline := time.Now().Add(100 * time.Second)
	for {
		pending := false
		for _, f := range e.subscriptions().(map[string]any)["items"].([]feed) {
			switch f.Status {
			case "updating":
				pending = true
			case "ok":
				if f.Count <= 0 {
					t.Fatal("no rules")
				}
			default:
				t.Fatal(f.ID, f.Status, "retry error", e.download(f.ID))
			}
		}
		if !pending {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("update timeout")
		}
		time.Sleep(100 * time.Millisecond)
	}
	for _, f := range e.live.Load().Feeds {
		t.Logf("%s: %d unique, etag=%t last-modified=%t sha256=%s", f.ID, f.Count, f.ETag != "", f.Modified != "", f.Digest)
		if err := e.download(f.ID); err != nil {
			t.Fatal("conditional update", err)
		}
	}
	e.Close()
	e2, err := New(e.dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e2.Close()
	for i, f := range e2.live.Load().Feeds {
		if f.idx == nil || f.Count != e.live.Load().Feeds[i].Count {
			t.Fatal("restart lost list", f.ID)
		}
	}
}

func TestTrustedFakeIP(t *testing.T) {
	for _, c := range []struct {
		url, host, ip string
		ok            bool
	}{
		{awa, "raw.githubusercontent.com", "198.18.0.82", true},
		{hgz, "raw.githubusercontent.com", "198.19.0.1", true},
		{hgz + "?extra", "raw.githubusercontent.com", "198.18.0.82", false},
		{awa, "other.example.org", "198.18.0.82", false},
		{awa, "raw.githubusercontent.com", "127.0.0.1", false},
		{awa, "raw.githubusercontent.com", "169.254.169.254", false},
		{awa, "raw.githubusercontent.com", "10.0.0.2", false},
	} {
		if allowedDial(c.url, c.host, netip.MustParseAddr(c.ip)) != c.ok {
			t.Fatal(c)
		}
	}
}
func TestPauseAndTrial(t *testing.T) {
	e := fresh(t)
	now := time.Now().Unix()
	ip := "192.168.1.9"
	if !e.filterClient(ip, false, now) {
		t.Fatal("default")
	}
	send(t, e, "pause", `{"device":"192.168.1.9","seconds":60}`)
	if e.filterClient(ip, false, now) || !e.filterClient("192.168.1.8", false, now) || !e.filterClient(ip, false, now+70) {
		t.Fatal("per-device timer")
	}
	send(t, e, "pause", `{"device":"192.168.1.9","seconds":0}`)
	if !e.filterClient(ip, false, now) {
		t.Fatal("resume")
	}
	send(t, e, "pause", `{"seconds":120}`)
	if e.filterClient("127.0.0.1", true, now) || e.filterClient(ip, false, now) {
		t.Fatal("global pause")
	}
	send(t, e, "pause", `{"seconds":0}`)
	e.Configure(ip, 100)
	if !e.filterClient(ip, false, now) || e.filterClient("192.168.1.8", false, now) {
		t.Fatal("trial")
	}
}
func TestUndoRecent(t *testing.T) {
	e := fresh(t)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["first.test"]}`)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["second.test"]}`)
	send(t, e, "rule", `{"kind":"black","action":"undo"}`)
	if !e.live.Load().decide("first.test", 1).block || e.live.Load().decide("second.test", 1).block {
		t.Fatal("unstable undo")
	}
	for _, action := range []string{"delete", "toggle", "edit"} {
		send(t, e, "rule", fmt.Sprintf(`{"kind":"black","action":"%s","domains":["first.test"],"old":"first.test","enabled":false}`, action))
		if e.live.Load().decide("first.test", 1).block {
			t.Fatal(action)
		}
		send(t, e, "rule", `{"kind":"black","action":"undo"}`)
		if !e.live.Load().decide("first.test", 1).block {
			t.Fatal("undo", action)
		}
	}
}

func TestSubscriptionCRUD(t *testing.T) {
	e := fresh(t)
	url := "https://example.org/adblock.txt"
	send(t, e, "subscription", fmt.Sprintf(`{"action":"save","name":"private list","url":%q,"enabled":false}`, url))
	read := func() []feed { return send(t, e, "subscriptions", "{}").(map[string]any)["items"].([]feed) }
	list := read()
	if len(list) != 1 || list[0].Status != "disabled" || list[0].URL != url {
		t.Fatal(list)
	}
	id := list[0].ID
	if _, err := e.Action("subscription", []byte(fmt.Sprintf(`{"action":"update","id":%q}`, id))); err == nil {
		t.Fatal("updating disabled subscription")
	}
	if _, err := e.Action("subscription", []byte(fmt.Sprintf(`{"action":"save","name":"duplicate","url":%q}`, url))); err == nil {
		t.Fatal("duplicate")
	}
	send(t, e, "subscription", fmt.Sprintf(`{"action":"save","id":%q,"name":"new name","url":%q,"enabled":false}`, id, url))
	if read()[0].Name != "new name" {
		t.Fatal("edit")
	}
	if err := e.Restore(e.Backup()); err != nil {
		t.Fatal(err)
	}
	send(t, e, "subscription", fmt.Sprintf(`{"action":"delete","id":%q}`, id))
	if len(read()) != 0 {
		t.Fatal("delete")
	}
}
func TestSearchHitsAndPagination(t *testing.T) {
	e := fresh(t)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ads.b.test","ads.a.test","other.test"]}`)
	n := "ads.b.test"
	e.account(time.Now(), "192.168.0.3", n, true, e.live.Load().decide(n, time.Now().Unix()), "")
	out := send(t, e, "rules", `{"kind":"black","offset":1,"limit":1,"search":"ADS."}`).(map[string]any)
	rs := out["items"].([]Rule)
	if out["total"] != 2 || len(rs) != 1 || rs[0].Domain != n || rs[0].Hits != 1 {
		t.Fatal(out)
	}
	if _, err := e.Action("rules", []byte(`{"kind":"black","offset":-1}`)); err == nil {
		t.Fatal("negative offset")
	}
}
func TestDeviceAndAuto(t *testing.T) {
	e := fresh(t)
	send(t, e, "observe", `{"action":"auto","auto":false}`)
	send(t, e, "observe", `{"action":"device","device":"192.168.1.2"}`)
	capture := func(ip string) { e.account(time.Now(), ip, "ads.example.com", true, decision{}, "") }
	capture("192.168.1.2")
	send(t, e, "observe", `{"action":"start"}`)
	send(t, e, "observe", `{"action":"mark"}`)
	capture("192.168.1.3")
	b := e.summary().(map[string]any)["observe"].(batch)
	if b.Captured != 0 || !b.Active || b.Auto {
		t.Fatal(b)
	}
	capture("192.168.1.2")
	send(t, e, "observe", `{"action":"stop"}`)
	b = e.summary().(map[string]any)["observe"].(batch)
	if b.Captured != 1 || b.Active || b.Pending != 1 {
		t.Fatal(b)
	}
}

func TestClientEvidence(t *testing.T) {
	e := fresh(t)
	now := time.Now()
	check := func(local, filtered, blocked int64) {
		t.Helper()
		s := e.summary().(map[string]any)
		if s["lastClientDNS"] != filtered || s["lastClientBlock"] != blocked || s["lastLocalDNS"] != local {
			t.Fatal(s)
		}
	}
	e.stats.Requests = 321
	e.stats.Total = 30
	check(0, 0, 0)
	e.account(now, "127.0.0.1", "example.org", true, decision{}, "")
	e.account(now, "::1", "example.org", true, decision{}, "")
	e.account(now, "192.168.1.10", "example.org", false, decision{}, "")
	e.account(now, "192.168.1.11", "example.org", true, decision{}, "TRANSPORT")
	check(now.Unix(), 0, 0)
	e.account(now, "192.168.1.12", "example.org", true, decision{}, "")
	check(now.Unix(), now.Unix(), 0)
	e.account(now, "fd00::2", "ads.example.org", true, decision{block: true}, "")
	check(now.Unix(), now.Unix(), now.Unix())
}

func TestScopedExceptionsAndMirrorIsolation(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{
		cachedSource(t, e, "main", "||Ads.Example.org^\n0.0.0.0 fixed.example.com\n||ads.example.org^"),
		cachedSource(t, e, "exceptions", "@@||ok.ads.example.org^\n@@||choice.example.net^"),
	}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ok.ads.example.org","choice.example.net"]}`)
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["global.ads.example.org"],"subdomains":true}`)
	check := func() {
		t.Helper()
		p = e.live.Load()
		for name, want := range map[string]bool{
			"ads.example.org": true, "one.ads.example.org": true,
			"notads.example.org": false, "ads.example.org.invalid": false, "ok.ads.example.org": false,
			"child.ok.ads.example.org": false, "a.global.ads.example.org": false, "fixed.example.com": true,
			"child.fixed.example.com": false, "choice.example.net": false,
		} {
			if d := p.decide(name, 1); d.block != want {
				t.Fatalf("%s: %+v", name, d)
			}
		}
		if p.clientDecision("choice.example.net", 1, clientRules{Deny: []string{"choice.example.net"}}).block {
			t.Fatal("device deny beat @@")
		}
		if p.Feeds[0].Duplicates != 1 || p.Feeds[0].ValidRules != 3 || p.Feeds[0].DedupRate != 1.0/3.0 {
			t.Fatal("wrong dedup metrics")
		}
	}
	check()
	if err := e.Restore(e.Backup()); err != nil {
		t.Fatal(err)
	}
	check()
	send(t, e, "subscription", `{"id":"exceptions","name":"exceptions","url":"https://exceptions.example.org/list","action":"save","enabled":false}`)
	if !e.live.Load().decide("ok.ads.example.org", 1).block || p.decide("ok.ads.example.org", 1).block {
		t.Fatal("exceptions leaked between generations")
	}
}

func TestRuleNormalizedGeneration(t *testing.T) {
	in := "||Ads.Example.org^\n0.0.0.0 a.test # comment\n@@||OK.Ads.Example.org^\ninvalid\n127.0.0.1 A.test.\n||ads.example.org^$image\n@@||ads.example.org^$image"
	parsed, err := parseDNSList(in, 100, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := parsed.canonical(); got != "a.test\n||ads.example.org^\n@@||ok.ads.example.org^" {
		t.Fatal(got)
	}
	second, err := parseDNSList(parsed.canonical(), 100, false)
	if err != nil || second.canonical() != parsed.canonical() {
		t.Fatal("non-idempotent", err)
	}
}

func TestScopedHashCollision(t *testing.T) {
	const a, b = "endpoint-2kqge2lg3kc30.test", "endpoint-q4q9bho0lbz5.test"
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "collision", "||"+a+"^\n@@||"+b+"^")}
	p.reindex()
	for i := 0; i < 10; i++ {
		if !p.decide("nested."+a, 1).block || p.decide("nested."+b, 1).block {
			t.Fatal("suffix collision")
		}
	}
}

func benchmarkFeed(tb testing.TB, text string) feed {
	tb.Helper()
	f := feed{ID: "test", Enabled: true}
	parsed, err := parseDNSList(text, 500000, true)
	if err != nil {
		tb.Fatal(err)
	}
	if err = f.compile(parsed); err != nil {
		tb.Fatal(err)
	}
	f.idx = makeIndex(parsed.names)
	f.mask = 1
	return f
}
func syntheticList(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, "endpoint-%d.example.org\n", i)
	}
	b.WriteString("@@||pass.endpoint-42.example.org^\n")
	return b.String()
}
func BenchmarkRuleCompile(b *testing.B) {
	text := syntheticList(10000)
	b.ReportAllocs()
	b.SetBytes(int64(len(text)))
	for b.Loop() {
		benchmarkFeed(b, text)
	}
}
func BenchmarkDNSLookup(b *testing.B) {
	p := newPolicy()
	p.Feeds = []feed{benchmarkFeed(b, syntheticList(10000))}
	p.reindex()
	for _, c := range []struct {
		label, name string
		block       bool
	}{
		{"exact", "endpoint-42.example.org", true},
		{"suffix", "one.endpoint-42.example.org", true},
		{"exception", "pass.endpoint-42.example.org", false},
		{"miss", "ordinary.example.org", false},
	} {
		b.Run(c.label, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if p.decide(c.name, 1).block != c.block {
					b.Fatal(c.name)
				}
			}
		})
	}
}

func TestZeroFalsePositivesReferenceSet(t *testing.T) {
	names := strings.Fields(exceptionText)
	if len(names) != len(protected) {
		t.Fatal("invalid or duplicate built-in exceptions")
	}
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "regression", "||"+strings.Join(names, "^\n||")+"^")}
	p.reindex()
	for _, n := range []string{"img.alicdn.com", "static.hdslb.com", "pay.weixin.qq.com", "cashier.alipay.com", "api.bilibili.com", "v.qq.com", "www.iqiyi.com", "www.netflix.com"} {
		if d := p.decide(n, 1); !d.protected || d.block {
			t.Fatalf("reference set false positive on %s: %+v", n, d)
		}
		if !p.decide("ads."+n, 1).block {
			t.Fatal("exception widened", n)
		}
	}
}
