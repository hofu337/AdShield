package engine

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func installLocal(t *testing.T, e *Engine, dir, allow, block string, upstream ...string) (int, int) {
	t.Helper()
	for name, body := range map[string]string{"allow.txt": allow, "block.txt": block} {
		if err := WriteLocalRules(filepath.Join(dir, name), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	a, b, err := e.ReloadLocalRules(dir, upstream...)
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

func TestLocalRules(t *testing.T) {
	e, dir := fresh(t), t.TempDir()
	if a, b, err := e.ReloadLocalRules(dir); a != 0 || b != 0 || err != nil {
		t.Fatal("legacy installation", a, b, err)
	}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ad.ok.example.com"]}`)
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["shop.example.com"],"subdomains":true}`)
	backup := e.Backup()
	const allow = "\ufeff! exceptions\r\n@@||OK.example.COM.^\r\nok.example.com\n"
	const block = "# list\n0.0.0.0 Example.com. ads.test # hosts\n127.0.0.1 ad.ok.example.com\n||ADS.TEST^\n::1 ipv6.test\n"
	if a, b := installLocal(t, e, dir, allow, block); a != 1 || b != 4 || e.LoadedDomains() != b {
		t.Fatal("normalization", a, b, e.LoadedDomains())
	}
	if err := e.Restore(backup); err != nil {
		t.Fatal(err)
	}
	p := e.live.Load()
	for n, want := range map[string]bool{
		"example.com": true, "news.example.com": true, "x.ads.test": true, "ipv6.test": true,
		"ad.ok.example.com": false, "a.shop.example.com": false, "notexample.com": false, "ads.test.safe.test": false,
	} {
		if p.decide(n, 1).block != want {
			t.Fatal(n)
		}
	}
	if p.clientDecision("ad.ok.example.com", 1, clientRules{Deny: []string{"ad.ok.example.com"}}).block {
		t.Fatal("device deny bypassed inherited allow")
	}
}

func TestLocalFailClosed(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "policy.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := NewCore(dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if _, _, err := e.ReloadLocalRules(dir); err == nil || e.live.Load().Auto || len(e.live.Load().Feeds) != 0 {
		t.Fatal("standalone core needs explicit rules, no observers or feeds")
	}
	if err = e.startAt("127.0.0.1:0"); err != invalid {
		t.Fatal("missing local files must prevent listening", err)
	}
	installLocal(t, e, dir, "good.test", "blocked.test")
	old := e.live.Load()
	path := filepath.Join(dir, "block.txt")
	for _, bad := range []string{"", "# empty", "good.test\n<bad>", "co.uk", "||a.test^$script", "127.0.0.1", "foo.test##banner", "@@||foo.test^", "allowed.test/ads"} {
		if WriteLocalRules(path, []byte(bad)) == nil {
			t.Fatal("accepted", bad)
		}
		if data, err := os.ReadFile(path); err != nil || string(data) != "blocked.test" {
			t.Fatal("modified old file", err)
		}
	}
	if err := os.WriteFile(path, []byte("partial.test\n||"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = e.ReloadLocalRules(dir); err == nil || e.live.Load() != old {
		t.Fatal("accepted malformed edit")
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(filepath.Join(dir, "allow.txt"), path); err != nil {
		t.Fatal(err)
	}
	if _, _, err = e.ReloadLocalRules(dir); err == nil || e.live.Load() != old {
		t.Fatal("accepted symlink")
	}
}

func TestLocalConcurrentReload(t *testing.T) {
	e, dir := fresh(t), t.TempDir()
	// The two names deliberately have the same 40-bit hash.
	const one, two = "endpoint-2kqge2lg3kc30.test", "endpoint-q4q9bho0lbz5.test"
	x, y := one, two
	upstream := map[string]string{one: "", two: "192.0.2.1:12345"}
	installLocal(t, e, dir, x, y, upstream[x])
	stop := make(chan struct{})
	var wg sync.WaitGroup
	defer func() { close(stop); wg.Wait() }()
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					p := e.live.Load()
					if p.decide(one, 1).block == p.decide(two, 1).block || p.decide(one, 1).block != (p.upstream == upstream[two]) {
						t.Error("mixed generation or collision")
						return
					}
				}
			}
		})
	}
	for range 12 {
		x, y = y, x
		installLocal(t, e, dir, x, y, upstream[x])
		if p := e.live.Load(); p.upstream != upstream[x] || p.decide(x, 1).block || !p.decide(y, 1).block {
			t.Fatal("generation not published")
		}
	}
}
