package engine

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMetricsOutcomesAndPrivacy(t *testing.T) {
	e := fresh(t)
	now := time.Now()
	e.account(now, "192.168.9.7", "ad.example.org", true, decision{block: true}, "", 2*time.Millisecond)
	e.account(now, "192.168.9.7", "bad.example.org", true, decision{block: true, source: "threat"}, "", 6*time.Millisecond)
	e.account(now, "192.168.9.8", "adult.example.org", true, decision{block: true, source: "adult"}, "", time.Millisecond)
	e.account(now, "192.168.9.7", "slow.example.org", true, decision{}, "TIMEOUT", 4*time.Second)
	e.account(now, "192.168.9.7", "ok.example.org", true, decision{}, "", 3*time.Millisecond)
	m := e.Metrics(24)
	for key, want := range map[string]uint64{"requests": 5, "blocked": 3, "ads": 1, "threats": 1, "adult": 1, "allowed": 1, "errors": 1} {
		if m[key] != want {
			t.Fatalf("%s = %v, want %d", key, m[key], want)
		}
	}
	if m["clients"] != 2 || m["domains"] != 5 || m["download"] != nil {
		t.Fatal(m)
	}
	cfg := defaultTracking()
	cfg.Anonymize = true
	raw, _ := json.Marshal(cfg)
	var req map[string]any
	json.Unmarshal(raw, &req)
	req["action"] = "save"
	raw, _ = json.Marshal(req)
	if _, err := e.Action("telemetry", raw); err != nil {
		t.Fatal(err)
	}
	e.account(now, "192.168.9.7", "ok.example.org", true, decision{}, "")
	logs, _ := json.Marshal(send(t, e, "logs", "{}"))
	if strings.Contains(string(logs), "192.168.9.7") || !strings.Contains(string(logs), "192.168.9.0") {
		t.Fatal(string(logs))
	}
	if _, err := e.Action("telemetry", []byte(`{"action":"clear"}`)); err != nil {
		t.Fatal(err)
	}
	if e.Metrics(24)["requests"] != uint64(0) || e.DNSStats().Requests != 0 {
		t.Fatal("clear failed")
	}
	cfg.QueryLog, cfg.Statistics = false, false
	raw, _ = json.Marshal(cfg)
	json.Unmarshal(raw, &req)
	req["action"] = "save"
	raw, _ = json.Marshal(req)
	send(t, e, "telemetry", string(raw))
	e.account(now, "192.168.9.7", "hidden.example.org", true, decision{}, "")
	if e.Metrics(24)["enabled"] != false || e.DNSStats().Requests != 0 {
		t.Fatal("disabled statistics collected queries")
	}
	logs, _ = json.Marshal(send(t, e, "logs", "{}"))
	if strings.Contains(string(logs), "hidden.example.org") {
		t.Fatal(string(logs))
	}
}

func TestMetricsConcurrentQueriesAndSampling(t *testing.T) {
	e := fresh(t)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 100 {
				e.account(time.Now(), "192.168.1.2", "ad.example.org", true, decision{block: true}, "", time.Millisecond)
			}
		})
	}
	wg.Wait()
	if e.Metrics(24)["requests"] != uint64(800) || e.Metrics(24)["blocked"] != uint64(800) {
		t.Fatal("concurrent count lost")
	}
	now := time.Now()
	e.sampleRX(rxSample{"eth1", 100, now.Add(-5 * time.Second)}, rxSample{"eth1", 5000100, now})
	if got := e.Metrics(24)["download"].(map[string]float64)["current"]; got != 1 {
		t.Fatal(got)
	}
	e.sampleRX(rxSample{"eth1", 100, now}, rxSample{"eth2", 200, now.Add(time.Second)})
	if e.Metrics(24)["download"] != nil {
		t.Fatal("interface change produced false sample")
	}
}
