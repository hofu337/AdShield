package engine

import (
	"errors"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestManualUpstream(t *testing.T) {
	for _, ip := range []string{"127.0.0.1", "::1"} {
		t.Run(ip, func(t *testing.T) {
			dir := t.TempDir()
			e, err := NewCore(dir, "")
			if err != nil {
				t.Fatal(err)
			}
			defer e.Close()
			installLocal(t, e, dir, "safe.ads.example.com", "ads.example.com", "")
			addr, calls := cacheUpstream(t)
			if err := e.startAt(net.JoinHostPort(ip, "0")); err != nil {
				t.Fatal(err)
			}
			endpoint := e.servers[0].PacketConn.LocalAddr().String()
			ask := func(network, name string, rcode int, want string) {
				t.Helper()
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
			for _, network := range []string{"udp", "tcp"} {
				ask(network, "ads.example.com", dns.RcodeSuccess, "0.0.0.0")
				ask(network, "safe.ads.example.com", dns.RcodeServerFailure, "")
				ask(network, "missing.example.org", dns.RcodeServerFailure, "")
			}
			if _, _, err := e.ReloadLocalRules(dir, endpoint); err == nil {
				t.Fatal("accepted self as upstream")
			}
			if _, _, err := e.ReloadLocalRules(dir, addr); err != nil {
				t.Fatal(err)
			}
			ask("udp", "safe.ads.example.com", dns.RcodeSuccess, "8.8.8.8")
			if _, _, err := e.ReloadLocalRules(dir, ""); err != nil {
				t.Fatal(err)
			}
			ask("udp", "safe.ads.example.com", dns.RcodeServerFailure, "")
			e.Close() // Wait for accounting after the last write.
			if s := e.DNSStats(); s.Total != 2 || s.Requests != 8 || s.Allowed != 1 || s.DNSErrors["NO_UPSTREAM"] != 5 || calls.Load() != 1 {
				t.Fatal(s, calls.Load())
			}
		})
	}
}

func TestStandaloneConfigAtomicity(t *testing.T) {
	e, dir := fresh(t), t.TempDir()
	if _, _, err := e.ReloadLocalRules(dir, ""); err == nil {
		t.Fatal("explicit reload accepted missing lists")
	}
	installLocal(t, e, dir, "safe.ads.test", "ads.test", "")
	w := &clientWriter{from: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)}}
	for n, code := range map[string]int{
		"ads.test.": dns.RcodeSuccess, "safe.ads.test.": dns.RcodeServerFailure, "normal.test.": dns.RcodeServerFailure,
	} {
		e.ServeDNS(w, new(dns.Msg).SetQuestion(n, dns.TypeAAAA))
		if w.msg.Rcode != code {
			t.Fatal(n, w.msg)
		}
	}
	if s := e.DNSStats(); s.Requests != 3 || s.Total != 1 || s.Allowed != 0 || s.DNSErrors["NO_UPSTREAM"] != 2 {
		t.Fatal(s)
	}
	backup := e.Backup()
	const addr = "[2001:db8::1]:12345"
	if _, _, err := e.ReloadLocalRules(dir, addr); err != nil {
		t.Fatal(err)
	}
	if err := e.Restore(backup); err != nil || e.live.Load().upstream != addr || !e.live.Load().decide("ads.test", 1).block {
		t.Fatal("console backup changed local configuration", err)
	}
	prev := e.live.Load()
	for _, bad := range []string{"resolver.example.org", "127.0.0.1:0", "[::]:12345", "[::ffff:127.0.0.1]:12345", "224.0.0.1:12345"} {
		if _, _, err := e.ReloadLocalRules(dir, bad); err == nil || e.live.Load() != prev {
			t.Fatal("accepted bad upstream", bad)
		}
	}
	if _, _, err := e.ReloadLocalRules(dir, addr, ""); err == nil || e.live.Load() != prev {
		t.Fatal("accepted ambiguous configuration")
	}
	if err := os.WriteFile(filepath.Join(dir, "block.txt"), []byte("# empty\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.ReloadLocalRules(dir, ""); err == nil || e.live.Load() != prev {
		t.Fatal("published a partial configuration")
	}
	listen := netip.MustParseAddrPort("[::1]:12345")
	if _, err := parseUpstream("[0:0:0:0:0:0:0:1]:12345", listen); err == nil {
		t.Fatal("expanded IPv6 loopback bypassed self check")
	}
}

func TestAllUpstreamsBoundRepeatedQuestions(t *testing.T) {
	e := fresh(t)
	q := new(dns.Msg).SetQuestion("repeat.test.", dns.TypeA)
	e.flights = map[dns.Question]int{q.Question[0]: 4}
	q.Question[0].Name = "Repeat.test."
	for _, addr := range []string{"192.0.2.1:12345", "[2001:db8::1]:12345"} {
		if m, failure := e.forward(q, false, "", addr); m != nil || failure != "BUSY" || len(e.flights) != 1 {
			t.Fatal(m, failure)
		}
	}
}

func TestStandaloneConflict(t *testing.T) {
	for _, proto := range []string{"tcp", "udp"} {
		t.Run(proto, func(t *testing.T) {
			var endpoint string
			if proto == "tcp" {
				l, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer l.Close()
				endpoint = l.Addr().String()
			} else {
				pc, err := net.ListenPacket("udp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer pc.Close()
				endpoint = pc.LocalAddr().String()
			}
			e := fresh(t)
			err := e.startAt(endpoint)
			if !errors.Is(err, syscall.EADDRINUSE) || !strings.Contains(err.Error(), "占用") || strings.Contains(err.Error(), endpoint) || e.Running() {
				t.Fatal(err)
			}
			if proto == "udp" {
				l, err := net.Listen("tcp", endpoint)
				if err != nil {
					t.Fatal("TCP listener leaked", err)
				}
				l.Close()
			}
		})
	}
}
