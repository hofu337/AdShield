package engine

import (
	"crypto/sha256"
	"fmt"
	"github.com/miekg/dns"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func cachedSource(t *testing.T, e *Engine, id, body string) feed {
	t.Helper()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	if err := os.WriteFile(e.path("feed-"+digest+".txt"), []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	f := feed{ID: id, URL: "https://" + id + ".example.org/list", Name: id, Enabled: true, Updated: time.Now().Unix(), Digest: digest}
	if err := e.loadFeed(&f); err != nil {
		t.Fatal(err)
	}
	return f
}
func TestUnifiedMembership(t *testing.T) {
	e := fresh(t)
	p := newPolicy()
	p.Feeds = []feed{
		cachedSource(t, e, "a", "ad4.example.cn\nshared.example.org\nopaque.example.cn\n"),
		cachedSource(t, e, "b", "adserver1.example.net\nshared.example.org"),
		cachedSource(t, e, "mirror", "0.0.0.0 opaque.example.cn\n||SHARED.example.org^\nad4.example.cn\n"),
	}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	if p.uniqueDomains != 4 || len(p.unified.rows) != 4 || p.Feeds[0].idx != p.Feeds[1].idx {
		t.Fatal("not deduplicated")
	}
	for n, want := range map[string]bool{"shared.example.org": true, "opaque.example.cn": false, "ad4.example.cn": true, "adserver1.example.net": true} {
		d := p.decide(n, 1)
		if !d.block || d.trusted != want {
			t.Fatal(n, d)
		}
	}
	for _, n := range []string{"child.ad4.example.cn", "ad4.example.net", "ads.unlisted.cn"} {
		if p.decide(n, 1).block {
			t.Fatal(n)
		}
	}
	send(t, e, "subscription", `{"action":"save","id":"a","url":"https://a.example.org/list","name":"A","enabled":false}`)
	q := e.live.Load()
	if q.unified != p.unified || !q.decide("ad4.example.cn", 1).block {
		t.Fatal("mirror disabled with first source")
	}
	send(t, e, "subscription", `{"action":"delete","id":"a"}`)
	send(t, e, "subscription", `{"action":"delete","id":"mirror"}`)
	q = e.live.Load()
	if q.uniqueDomains != 2 || q.decide("ad4.example.cn", 1).block || !q.decide("adserver1.example.net", 1).block || q.decide("shared.example.org", 1).trusted {
		t.Fatal("stale membership")
	}
	if !p.decide("shared.example.org", 1).trusted {
		t.Fatal("published index changed")
	}
	if err := e.Restore(e.Backup()); err != nil || e.live.Load().uniqueDomains != 2 {
		t.Fatal("restore", err)
	}
	if _, err := e.Action("subscription", []byte(`{"action":"save","name":"alias","url":"https://B.EXAMPLE.ORG:443/list"}`)); err == nil {
		t.Fatal("URL alias accepted")
	}
}
func TestAllSourcesAndCollision(t *testing.T) {
	e := fresh(t)
	p := newPolicy()
	p.Feeds = nil
	const a = "endpoint-2kqge2lg3kc30.test"
	const b = "endpoint-q4q9bho0lbz5.test"
	for i := 0; i < 16; i++ {
		name := a
		if i == 15 {
			name = b
		}
		p.Feeds = append(p.Feeds, cachedSource(t, e, fmt.Sprintf("s%d", i), fmt.Sprintf("domain%d.example.com\n%s", i, name)))
	}
	p.reindex()
	if p.unified.lookup(a, fnv40(a)) != 32767 || p.unified.lookup(b, fnv40(b)) != 32768 || p.uniqueDomains != 18 {
		t.Fatal("collision across sources")
	}
	p.Feeds[15].Enabled = false
	p.reindex()
	if !p.decide(a, 1).trusted || p.decide(b, 1).block {
		t.Fatal("enable mask")
	}
	p.Feeds[0] = cachedSource(t, e, "s0", "new.example.org")
	p.reindex()
	if p.decide("domain0.example.com", 1).block || !p.decide("new.example.org", 1).block || !p.decide(a, 1).trusted {
		t.Fatal("source swap")
	}
}
func TestPendingPromotion(t *testing.T) {
	e := fresh(t)
	n := "opaque.example.org"
	now := time.Now()
	for i := 0; i < 3; i++ {
		p := e.live.Load().clone()
		if i > 0 {
			p.Feeds = append(p.Feeds, cachedSource(t, e, fmt.Sprint("list", i), n+fmt.Sprintf("\nother%d.example.org", i)))
		}
		if err := e.commit(p); err != nil {
			t.Fatal(err)
		}
		e.account(now.Add(time.Duration(i)*time.Second), "127.0.0.1", n, true, p.decide(n, 1), "")
	}
	e.flushConfirmed()
	if len(e.live.Load().Black) != 1 {
		t.Fatal("confirmed rule missing")
	}
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["opaque.example.org"]}`)
	if e.live.Load().decide(n, 1).block {
		t.Fatal("allow lost")
	}
}
func TestPositiveAddress(t *testing.T) {
	for _, tc := range []struct {
		records string
		ok      bool
	}{
		{"", false}, {"x.test. 5 IN A 0.0.0.0", false}, {"x.test. 5 IN A 127.0.0.1", false}, {"x.test. 5 IN A 10.1.1.1", false},
		{"other.test. 5 IN A 8.8.8.8", false}, {"x.test. 5 IN CNAME x.test.", false}, {"x.test. 5 IN CNAME a.test.\na.test. 5 IN A 8.8.8.8", true},
	} {
		m := new(dns.Msg).SetQuestion("x.test.", dns.TypeA)
		for _, s := range strings.Split(tc.records, "\n") {
			if s != "" {
				rr, err := dns.NewRR(s)
				if err != nil {
					t.Fatal(err)
				}
				m.Answer = append(m.Answer, rr)
			}
		}
		if positiveAddress(m) != tc.ok {
			t.Fatal(tc.records)
		}
		m.Rcode = dns.RcodeNameError
		if positiveAddress(m) {
			t.Fatal("NXDOMAIN")
		}
	}
}
func TestSinkholeGrammar(t *testing.T) {
	names, err := parseList("address=/ad.example.cn/#\naddress=/ads.example.org/::\naddress=/ad.example.cn/0.0.0.0\naddress=/service.example.cn/8.8.8.8\nserver=/news.example.cn/1.1.1.1\naddress=/example.com/path/#\n||page.example.cn^$script", 100)
	if err != nil || !slices.Equal(names, []string{"ad.example.cn", "ads.example.org"}) {
		t.Fatal(names, err)
	}
}
func TestSubscriptionUnionSnapshot(t *testing.T) {
	base := os.Getenv("ADSHIELD_LIST_DIR")
	if base == "" {
		t.Skip("requires the pinned snapshots")
	}
	e := fresh(t)
	p := newPolicy()
	uniq := map[string]int{}
	for i, id := range []string{"awa", "hgz"} {
		raw, err := os.ReadFile(filepath.Join(base, id+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		f := cachedSource(t, e, id, string(raw))
		for _, row := range f.idx.rows {
			uniq[row.name]++
		}
		p.Feeds[i] = f
	}
	p.reindex()
	if len(uniq) != p.uniqueDomains {
		t.Fatal("union size")
	}
	before, after, blocked := 0, 0, 0
	for n, count := range uniq {
		d := p.decide(n, 1)
		if d.block == (sensitive(n) || protected[n]) {
			t.Fatal("wrong protection", n)
		}
		if d.block {
			blocked++
			if count > 1 || adLabel(n) {
				before++
			}
		}
		if d.trusted {
			after++
		}
	}
	t.Logf("feed counts %d + %d, overlap %d, union %d, blocked %d, protected/bypassed %d, auto-blacklist eligible r2 %d r3 %d", p.Feeds[0].Count, p.Feeds[1].Count, p.Feeds[0].Count+p.Feeds[1].Count-len(uniq), len(uniq), blocked, len(uniq)-blocked, before, after)
	if after <= before {
		t.Fatal("no new eligible domains")
	}
}

// Inspect one cache in isolation before exercising multi-source publication.
func (e *Engine) loadFeed(f *feed) error {
	names, err := e.readFeed(f)
	if err == nil && (len(names) > 0 || f.match != nil) {
		f.idx = makeIndex(names)
		f.mask = 1
	}
	return err
}

func TestLabelScope(t *testing.T) {
	for _, n := range []string{"ad4.com.cn", "adserver1.co.uk", "adtech.net", "admin.example.org", "address.example.org"} {
		if dedicatedAdHost(n) {
			t.Fatal(n)
		}
	}
	for _, n := range []string{"ad4.sina.com.cn", "adserver1.example.org", "ads3-normal.example.org", "guanggao.example.cn"} {
		if !dedicatedAdHost(n) {
			t.Fatal(n)
		}
	}
}

func TestSensitiveMirrorDoesNotCancelProtection(t *testing.T) {
	e := fresh(t)
	p := newPolicy()
	p.Feeds = []feed{cachedSource(t, e, "one", "video.market.xiaomi.com"), cachedSource(t, e, "two", "||video.market.xiaomi.com^\n||ads.example.net^")}
	p.reindex()
	if p.decide("video.market.xiaomi.com", 1).block || !p.decide("cdn.ads.example.net", 1).block {
		t.Fatal("mixed-source protection did not preserve explicit subtree scope")
	}
}

func TestConfirmedNamesOnly(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "source", "ads.example.org\ntracker.example.net")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, n := range []string{"unknown.example.net", "tracker.example.net", "ads.example.org", "pay.weixin.qq.com"} {
		e.account(now, "127.0.0.1", n, true, p.decide(n, now.Unix()), "")
	}
	send(t, e, "rule", `{"action":"add","kind":"white","domains":["ads.example.org"]}`)
	e.flushConfirmed()
	p = e.live.Load()
	if len(p.Black) != 0 || len(p.White) != 2 || p.White["pay.weixin.qq.com"].Source != "protected" {
		t.Fatal(p.Black, p.White)
	}
}
