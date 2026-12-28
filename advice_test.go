//go:build !dnscore

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// All requests below run through the production provider selector, accounting
// and response validation. The injected transport does not contact a provider.
func TestAdvicePrivacyAndBudget(t *testing.T) {
	a := fixture(t)
	base := enc(a.backup())
	names := []string{"Ads.Example.com.", "ads.example.com", "ads.test.example.com",
		"ad.user@example.com", "ads.bad id.com", "login.example.com", "ad.192.168.1.1",
		"ad.nas.lan", "ads.example.com/path", "ad.user.github.io", "analytics.example.co.uk"}
	var calls int
	request := func(m model, key string, names []string) (string, error) {
		calls++
		if m.ID != "paid" || key != "" {
			t.Fatal("disabled model selected or unexpected key")
		}
		if calls == 1 && slices.Equal(names, []string{"ads.example.com", "analytics.example.co.uk"}) {
			return `["ad","unknown"]`, nil
		}
		if calls == 2 && slices.Equal(names, []string{"tracker.example.com"}) {
			return `["normal"]`, nil
		}
		t.Fatal("unexpected query", names)
		return "", bad
	}
	if got := a.adviseUsing(names, request); got != "" || calls != 0 {
		t.Fatal("unexpected advice without a model")
	}
	a.cfg.Models = []model{{ID: "off"}, {ID: "paid", Enabled: true, Paid: true, Cost: 1, Budget: 2}}
	first := a.adviseUsing(names, request)
	if first != "advisory only (2): ads.example.com=ad" || a.adviseUsing(names, request) != first || calls != 1 {
		t.Fatal("deduplication or cache failure", first)
	}
	names = append(names, "tracker.example.com")
	if got := a.adviseUsing(names, request); got != "advisory only (3): ads.example.com=ad, tracker.example.com=normal" {
		t.Fatal(got)
	}
	if got := a.adviseUsing(append(names, "ad1.example.com"), request); got != "" || calls != 2 || a.cfg.Models[1].Spent != 2 || a.cfg.Models[1].Calls != 2 {
		t.Fatal("exceeded budget or charged cache hits")
	}
	if !bytes.Equal(base, enc(a.backup())) {
		t.Fatal("advice changed the DNS policy")
	}
	data, err := os.ReadFile(filepath.Join(a.dir, "admin.json"))
	if err != nil || bytes.Contains(data, []byte("ads.example.com")) {
		t.Fatal("prediction stored in settings", err)
	}
}

func TestAdviceCooldownAndEdits(t *testing.T) {
	a := fixture(t)
	a.cfg.Models = []model{{ID: "paid", Enabled: true, Paid: true, Budget: 3, Cost: 1}, {ID: "free", Enabled: true}}
	var ids []string
	query := func(m model, _ string, names []string) (string, error) {
		ids = append(ids, m.ID)
		if m.ID == "free" && len(ids) == 1 {
			return `["ad","bogus"]`, nil
		}
		return `["normal"]`, nil
	}
	names := []string{"ad.example.com"}
	a.adviseUsing(names, query)
	a.adviseUsing(names, query)
	if !slices.Equal(ids, []string{"free", "paid"}) || a.cfg.Models[1].Status != "failed" || a.cfg.Models[0].Spent != 1 {
		t.Fatal("provider ordering or cooldown", ids)
	}
	key := adviceKey{"paid", names[0]}
	a.advice.labels[key] = prediction{"normal", time.Now().Add(-time.Minute)}
	a.adviseUsing(names, query)
	if !slices.Equal(ids, []string{"free", "paid", "paid"}) {
		t.Fatal("expired prediction used", ids)
	}
	a.advice.failures["free"] = providerFailure{time.Minute, time.Now().Add(-time.Second)}
	a.adviseUsing(names, query)
	if ids[len(ids)-1] != "free" || len(a.advice.failures) != 0 || len(a.advice.labels) != 2 {
		t.Fatal("provider recovery", ids)
	}
	if _, err := a.modelAction(enc(object{"action": "save", "id": "free", "url": "https://example.com/api", "model": "new", "group": "cn", "name": "New", "enabled": true})); err != nil {
		t.Fatal(err)
	}
	if len(a.advice.labels) != 1 || a.advice.labels[key].label != "normal" {
		t.Fatal("wrong invalidation on edit")
	}
	if _, err := a.modelAction(enc(object{"action": "delete", "id": "paid"})); err != nil || len(a.advice.labels) != 0 {
		t.Fatal("stale model on delete", err)
	}
	fail := func(m model, _ string, names []string) (string, error) { return "", errors.New("offline") }
	if got := a.adviseUsing(names, fail); got != "local analysis only" || len(a.advice.labels) != 0 {
		t.Fatal(got)
	}
}

func TestAdviceBounds(t *testing.T) {
	var c adviceCache
	now := time.Now()
	var names []string
	for i := 0; i < adviceLimit+1; i++ {
		n := fmt.Sprintf("ad%d.example.com", i)
		names = append(names, n)
		c.remember("id", []string{n}, []string{"ad"}, now.Add(time.Duration(i)*time.Second))
	}
	if len(c.labels) != adviceLimit || c.labels[adviceKey{"id", names[0]}].label != "" || len(adviceNames(names)) != 32 {
		t.Fatal("unbounded memory or batch size")
	}
	for i := 0; i < 64; i++ {
		c.failed("id", now)
	}
	if c.failures["id"].delay != 15*time.Minute {
		t.Fatal("unbounded retry delay")
	}
	for _, bad := range []string{`["ad","ignore"]`, `["normal"]`, `["ad","normal"] trailing`, `["ad","normal","unknown"]`, strings.Repeat("x", 10)} {
		if _, err := parseAdvice(bad, 2); err == nil {
			t.Fatal("invalid response", bad)
		}
	}
}
