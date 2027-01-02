package engine

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestUpstreamOutcomes(t *testing.T) {
	t.Parallel()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ready := make(chan struct{})
	up := &dns.Server{PacketConn: pc, NotifyStartedFunc: func() { close(ready) }, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		opt := q.IsEdns0()
		if opt == nil || opt.UDPSize() != 1232 {
			t.Errorf("unbounded upstream size %v", opt)
		}
		m := new(dns.Msg).SetReply(q)
		switch q.Question[0].Name {
		case "deny.test.":
			m.Rcode = dns.RcodeRefused
		case "fail.test.":
			m.Rcode = dns.RcodeServerFailure
		case "slow.test.":
			return
		case "wrong.test.":
			m.Question[0].Name = "unrelated.test."
		case "missing.test.":
			m.Rcode = dns.RcodeNameError
		}
		_ = w.WriteMsg(m)
	})}
	go func() { _ = up.ActivateAndServe() }()
	defer up.Shutdown()
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("upstream startup")
	}
	e := fresh(t)
	if err := e.SetUpstream(pc.LocalAddr().String()); err != nil {
		t.Fatal(err)
	}
	w := &clientWriter{from: &net.UDPAddr{IP: net.ParseIP("192.168.0.2"), Port: 2101}}
	for _, c := range []struct {
		name, code string
		rcode      int
	}{
		{"deny.test.", "REFUSED", dns.RcodeRefused},
		{"fail.test.", "SERVFAIL", dns.RcodeServerFailure},
		{"wrong.test.", "INVALID_REPLY", dns.RcodeServerFailure},
		{"slow.test.", "TIMEOUT", dns.RcodeServerFailure},
		{"missing.test.", "", dns.RcodeNameError},
	} {
		q := new(dns.Msg).SetQuestion(c.name, dns.TypeA).SetEdns0(65535, false)
		before := time.Now()
		e.ServeDNS(w, q)
		if elapsed := time.Since(before); elapsed > 4*time.Second {
			t.Fatalf("deadline exceeded %s %s", c.name, elapsed)
		}
		if w.msg == nil || w.msg.Id != q.Id || w.msg.Rcode != c.rcode || q.IsEdns0().UDPSize() != 65535 {
			t.Fatal(c.name, w.msg)
		}
		if len(e.slots) != 0 || len(e.flights) != 0 {
			t.Fatal("slot leaked")
		}
		if c.code != "" {
			s := e.DNSStats()
			if s.DNSErrors[c.code] != 1 || s.Unmatched != 0 || s.Total != 0 {
				t.Fatal(c.code, s)
			}
			logs := send(t, e, "logs", `{"category":"error"}`).(map[string]any)["items"].([]entry)
			if len(logs) == 0 || !strings.Contains(logs[0].Message, c.code) {
				t.Fatal(c.code, logs)
			}
		}
	}
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["normal.test"]}`)
	e.ServeDNS(w, new(dns.Msg).SetQuestion("normal.test.", dns.TypeAAAA).SetEdns0(65535, false))
	e.Configure("192.168.0.10", 100)
	e.ServeDNS(w, new(dns.Msg).SetQuestion("outside.test.", dns.TypeA).SetEdns0(65535, false))
	if s := e.DNSStats(); s.Requests != 7 || s.Unmatched != 1 || s.Allowed != 1 || s.Excluded != 1 || len(s.DNSErrors) != 4 {
		t.Fatal(s)
	}
}

type failedDNSWriter struct{ clientWriter }

func (*failedDNSWriter) WriteMsg(*dns.Msg) error { return net.ErrClosed }

func TestFailureCounters(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "totals.json"), []byte(`{"Stats":{"Requests":10,"Total":4}}`), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := New(dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	w := clientWriter{from: &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 2102}}
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ads.test"]}`)
	q := new(dns.Msg).SetQuestion("ads.test.", dns.TypeA)
	for len(e.slots) < cap(e.slots) {
		e.slots <- struct{}{}
	}
	e.ServeDNS(&w, q)
	if w.msg == nil || w.msg.Rcode != dns.RcodeServerFailure {
		t.Fatal(w.msg)
	}
	for len(e.slots) > 0 {
		<-e.slots
	}
	e.ServeDNS(&failedDNSWriter{w}, q)
	s := e.DNSStats()
	if s.Total != 4 || s.Requests != 12 || s.DNSErrors["WRITE_FAILED"] != 1 || s.DNSErrors["BUSY"] != 1 {
		t.Fatal(s)
	}
	s.DNSErrors["BUSY"] = 8
	e.Close()
	next, err := New(dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	if s := next.DNSStats(); s.Total != 4 || s.DNSErrors["BUSY"] != 1 {
		t.Fatal(s)
	}
}

func TestSlowTCPReader(t *testing.T) {
	t.Parallel()
	c, peer := net.Pipe()
	defer c.Close()
	defer peer.Close()
	done := make(chan error, 1)
	go func() { _, err := (boundedConn{c}).Write([]byte("dns")); done <- err }()
	select {
	case err := <-done:
		if !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("TCP writer stuck")
	}
}

func TestCoreCountsWithoutClientHistory(t *testing.T) {
	e, err := NewCore(t.TempDir(), "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	e.account(time.Now(), "10.0.0.1", "deny.test", true, decision{block: true}, "")
	e.account(time.Now(), "10.0.0.1", "slow.test", true, decision{}, "TIMEOUT")
	s := e.DNSStats()
	if s.Total != 1 || s.Requests != 2 || s.DNSErrors["TIMEOUT"] != 1 || len(e.clientsSeen) != 0 || len(e.log) != 0 {
		t.Fatal(s)
	}
}

type clientWriter struct {
	dns.ResponseWriter
	from net.Addr
	msg  *dns.Msg
}

func (w *clientWriter) RemoteAddr() net.Addr      { return w.from }
func (w *clientWriter) WriteMsg(m *dns.Msg) error { w.msg = m; return nil }
