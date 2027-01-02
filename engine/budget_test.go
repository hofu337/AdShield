package engine

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func response(body []byte) *http.Response {
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewReader(body)), Header: http.Header{"Etag": []string{"test"}, "Last-Modified": []string{"Tue, 09 Dec 2025 11:00:00 GMT"}}}
}
func TestRuleBudgetAndDefaults(t *testing.T) {
	f := defaults()
	if !f[0].Enabled || f[0].ID != "hagezi" || f[1].Enabled || f[2].Enabled {
		t.Fatal("wrong fresh subscriptions")
	}
	e := &Engine{}
	if e.RuleMemoryBudget() == 0 {
		t.Fatal("missing system budget")
	}
	for _, tier := range hgzTiers {
		e.ruleBudget = residentBytes() + estimateCompile(tier.size, tier.rows, 0) + 2*MiB
		candidates := e.candidates(f[0])
		if len(candidates) == 0 || candidates[0].name != tier.name {
			t.Fatal(tier, candidates, e.ruleBudget)
		}
	}
	e.ruleBudget = 1
	if e.candidates(f[0]) != nil {
		t.Fatal("no memory but attempted to reload")
	}
	for _, url := range []string{"https://custom.example.org/rules", hgz} {
		got := e.candidates(feed{ID: "custom", URL: url})
		if len(got) != 1 || got[0].url != url {
			t.Fatal("custom source rewritten", got)
		}
	}
}
func TestRuleBudgetRetainsLive(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "one", "prior.example.org")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	e.ruleBudget = 1
	before := e.Backup()
	f := p.Feeds[0]
	if err := e.acceptResponse(f, tierForURL(f.URL), nil, response([]byte("new.example.org")), true); !errors.Is(err, errRuleBudget) {
		t.Fatal(err)
	}
	if err := e.Restore(before); !errors.Is(err, errRuleBudget) {
		t.Fatal(err)
	}
	if e.live.Load() != p || !p.decide("prior.example.org", 1).block || !e.cachedSnapshot(f.Digest) {
		t.Fatal("old version lost")
	}
}
func TestColdStartRSS(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	start, rss := time.Now(), residentBytes()
	p.Feeds = []feed{cachedSource(t, e, "fixture", syntheticList(10000))}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	if rss == 0 || !p.decide("endpoint-4.example.org", 1).block {
		t.Fatal("cold load")
	}
	t.Logf("10000 DNS rules cold compile=%s RSS/peak before=%d after=%d", time.Since(start), rss, residentBytes())
}
func TestHaGeZiWholeSnapshots(t *testing.T) {
	dir := os.Getenv("ADSHIELD_HAGEZI_DIR")
	if dir == "" {
		t.Skip("requires locally saved full HaGeZi light/multi/pro-onlydomains snapshots")
	}
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = defaults()
	e.live.Store(p)
	for i, filename := range []string{"light", "multi", "pro", "light"} {
		tier := hgzTiers[(5-i)%3]
		raw, err := os.ReadFile(filepath.Join(dir, filename+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		old := e.live.Load()
		before := residentBytes()
		start := time.Now()
		if err = e.acceptResponse(old.Feeds[0], tier, nil, response(raw), i > 0); err != nil {
			t.Fatalf("%s: %v", filename, err)
		}
		current := e.live.Load()
		f := current.Feeds[0]
		if f.Tier != tier.name || f.Count < tier.rows/2 || !e.cachedSnapshot(f.Digest) || current == old || f.ETag == "" || f.Modified == "" {
			t.Fatal(filename, "publication failed", f.Count)
		}
		if i > 0 && f.PreviousDigest != old.Feeds[0].Digest {
			t.Fatal("old generation lost")
		}
		for _, name := range []string{"telemetry.001-studio.com", "one.telemetry.001-studio.com"} {
			if !current.decide(name, 1).block {
				t.Fatal(filename, "unmatched", name)
			}
		}
		for _, name := range []string{"img.alicdn.com", "api.bilibili.com", "pay.weixin.qq.com"} {
			if current.decide(name, 1).block {
				t.Fatal(filename, "false positive", name)
			}
		}
		var stats runtime.MemStats
		runtime.ReadMemStats(&stats)
		t.Logf("%s rules=%d normalized SHA256=%s compile=%s resident/peak before=%d after=%d heap=%d", tier.name, f.Count, f.Digest, time.Since(start), before, residentBytes(), stats.HeapInuse)
	}
	send(t, e, "subscription", `{"action":"rollback","id":"hagezi","confirm":true}`)
	if got := e.live.Load().Feeds[0]; got.Tier != "Pro" || got.PreviousTier != "Lite" {
		t.Fatal("wrong tier on rollback")
	}
	e.Close()
	start := time.Now()
	restored, err := New(e.dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	if got := restored.live.Load().Feeds[0]; got.Tier != "Pro" || !restored.live.Load().decide("one.telemetry.001-studio.com", 1).block {
		t.Fatal("restart lost policy", got)
	}
	t.Logf("Pro restart elapsed=%s resident/peak=%d", time.Since(start), residentBytes())
}

func TestMixedAndConditionalBudget(t *testing.T) {
	e := fresh(t)
	f := defaults()[0]
	f.idx, f.ETag, f.Tier = new(index), "etag", "Pro"
	e.ruleBudget = 1
	if choices := e.candidates(f); len(choices) != 1 || choices[0].name != "Pro" {
		t.Fatal("conditional revalidation unavailable", choices)
	}
	raw := bytes.Repeat([]byte("||ordinary.example.org^\n"), 120000)
	raw = append(raw, []byte("||ad.example.org^\n@@||allowed.example.org^\n")...)
	if pairedCandidates(raw, false) != 2 || pairedCandidates(raw, true) != 1 {
		t.Fatal("incorrect candidate memory count")
	}
}
