package engine

import (
	"github.com/miekg/dns"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type clientWriter struct {
	dns.ResponseWriter
	from net.Addr
	msg  *dns.Msg
}

func (w *clientWriter) RemoteAddr() net.Addr      { return w.from }
func (w *clientWriter) WriteMsg(m *dns.Msg) error { w.msg = m; return nil }

func fresh(t *testing.T) *Engine {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"adshield.conf", "allow.txt", "block.txt"} {
		b, err := os.ReadFile(filepath.Join("..", name))
		if err != nil {
			t.Fatal(err)
		}
		replace(t, dir, name, string(b))
	}
	e, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	return e
}
func setUpstream(t *testing.T, e *Engine, addr string) {
	t.Helper()
	replace(t, e.dir, "adshield.conf", "listen="+e.live.Load().listen+"\nupstream="+addr+"\n")
	if err := e.Reload(); err != nil {
		t.Fatal(err)
	}
}

func TestManualUpstream(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1"} {
		t.Run(ip, func(t *testing.T) {
			e := fresh(t)
			addr, calls := cacheUpstream(t)
			// Let the kernel pick a free test port on a loopback interface.
			e.live.Load().listen = net.JoinHostPort(ip, "0")
			if err := e.Start(); err != nil {
				t.Fatal(err)
			}
			endpoint := e.servers[0].PacketConn.LocalAddr().String()
			e.live.Load().listen = endpoint
			ask := func(name string, rcode int, want string) {
				t.Helper()
				for _, network := range []string{"udp", "tcp"} {
					q := new(dns.Msg).SetQuestion(name+".", dns.TypeA)
					c := dns.Client{Net: network, Timeout: 4 * time.Second}
					m, _, err := c.Exchange(q, endpoint)
					if err != nil || m.Rcode != rcode || m.Id != q.Id {
						t.Fatal(name, err, m)
					}
					if want != "" && (len(m.Answer) != 1 || m.Answer[0].(*dns.A).A.String() != want) {
						t.Fatal(name, m)
					}
				}
			}
			ask("ads.example.com", 0, "0.0.0.0")
			ask("safe.ads.example.com", dns.RcodeServerFailure, "")
			ask("missing.example.org", dns.RcodeServerFailure, "")
			if s := e.DNSStats(); s.Total != 2 || s.DNSErrors["NO_UPSTREAM"] != 4 || calls.Load() != 0 {
				t.Fatal(s)
			}
			setUpstream(t, e, addr)
			q := new(dns.Msg).SetQuestion("safe.ads.example.com.", dns.TypeA)
			d := dns.Client{Net: "udp", Timeout: 3 * time.Second}
			m, _, err := d.Exchange(q, endpoint)
			if err != nil || len(m.Answer) != 1 || m.Answer[0].(*dns.A).A.String() != "8.8.8.8" || calls.Load() != 1 {
				t.Fatal(err, m)
			}
			setUpstream(t, e, "")
			ask("safe.ads.example.com", dns.RcodeServerFailure, "")
			if calls.Load() != 1 {
				t.Fatal("upstream used after removal")
			}
		})
	}
}
func TestBadConfigNotPublished(t *testing.T) {
	e := fresh(t)
	prev := e.live.Load()
	for _, cfg := range []string{
		"", "listen=127.0.0.1:5354", "upstream=1.1.1.1:53", "listen=0.0.0.0:5354", "listen=[::]:5354",
		"listen=127.0.0.1:53", "listen=127.0.0.1:5355", "listen=127.0.0.1:5354\nfoo=test",
		"listen=127.0.0.1:5354\nupstream=127.0.0.1:5354",
		"listen=127.0.0.1:5354\nupstream=resolver.example.org:53",
		"listen=127.0.0.1:5354\nupstream=\nupstream=127.0.0.1:53",
		"listen=127.0.0.1:5354\nupstream=[::ffff:127.0.0.1]:5354",
	} {
		replace(t, e.dir, "adshield.conf", cfg)
		if e.Reload() == nil || e.live.Load() != prev {
			t.Fatal(cfg)
		}
	}
	setUpstream(t, e, "[2001:db8::53]:53")
}
