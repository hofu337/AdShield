package engine

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func replace(t *testing.T, dir, name, body string) {
	t.Helper()
	tmp := filepath.Join(dir, ".next")
	if err := os.WriteFile(tmp, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
}

func installLocal(t *testing.T, e *Engine, allow, block string) (int, int) {
	t.Helper()
	replace(t, e.dir, "allow.txt", allow)
	replace(t, e.dir, "block.txt", block)
	if err := e.Reload(); err != nil {
		t.Fatal(err)
	}
	_, _, a, b := e.Settings()
	return a, b
}

func TestLocalRules(t *testing.T) {
	e := fresh(t)
	const allow = "\ufeff! exceptions\r\n@@||OK.example.COM.^\r\nok.example.com\n"
	const block = "# list\n0.0.0.0 Example.com. ads.test # hosts\n127.0.0.1 ad.ok.example.com\n||ADS.TEST^\n::1 ipv6.test\n"
	if a, b := installLocal(t, e, allow, block); a != 1 || b != 4 {
		t.Fatal("normalization", a, b)
	}
	p := e.live.Load()
	for n, want := range map[string]bool{
		"example.com": true, "news.example.com": true, "x.ads.test": true, "ipv6.test": true,
		"ad.ok.example.com": false, "a.shop.example.com": true, "notexample.com": false, "ads.test.safe.test": false,
	} {
		if (p.decide(n) == localBlock) != want {
			t.Fatal(n)
		}
	}
}
func TestLocalFailClosed(t *testing.T) {
	e := fresh(t)
	dir := e.dir
	installLocal(t, e, "good.test", "blocked.test")
	old := e.live.Load()
	path := filepath.Join(dir, "block.txt")
	for _, bad := range []string{"", "# empty", "good.test\n<bad>", "co.uk", "||a.test^$script", "127.0.0.1", "foo.test##banner", "@@||foo.test^", "allowed.test/ads"} {
		if CheckLocalRules("block.txt", strings.NewReader(bad)) == nil {
			t.Fatal("accepted", bad)
		}
		replace(t, dir, "block.txt", bad)
		if e.Reload() == nil || e.live.Load() != old {
			t.Fatal("published invalid edit", bad)
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "allow.txt"), path); err != nil {
		t.Fatal(err)
	}
	if e.Reload() == nil || e.live.Load() != old {
		t.Fatal("accepted symlink")
	}
}

func TestLocalConcurrentReload(t *testing.T) {
	e := fresh(t)
	// The two names deliberately have the same 40-bit hash.
	const one, two = "endpoint-2kqge2lg3kc30.test", "endpoint-q4q9bho0lbz5.test"
	x, y := one, two
	installLocal(t, e, x, y)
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
					if p.decide(one) == p.decide(two) {
						t.Error("mixed generation or collision")
						return
					}
				}
			}
		})
	}
	for range 12 {
		x, y = y, x
		installLocal(t, e, x, y)
		if p := e.live.Load(); p.decide(x) != localAllow || p.decide(y) != localBlock {
			t.Fatal("generation not published")
		}
	}
}
