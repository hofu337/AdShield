package engine

import (
	"errors"
	"net"
	"os"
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
	setUpstream(t, e, pc.LocalAddr().String())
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
		}
	}
	if s := e.DNSStats(); s.Requests != 5 || s.Unmatched != 1 || len(s.DNSErrors) != 4 {
		t.Fatal(s)
	}
}

type failedDNSWriter struct{ clientWriter }

func (*failedDNSWriter) WriteMsg(*dns.Msg) error { return net.ErrClosed }

func TestFailureCounters(t *testing.T) {
	e := fresh(t)
	w := &clientWriter{from: &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 15157}}
	q := new(dns.Msg).SetQuestion("ads.example.com.", dns.TypeA)
	e.ServeDNS(&failedDNSWriter{*w}, q)
	for range cap(e.slots) {
		e.slots <- struct{}{}
	}
	e.ServeDNS(w, q)
	if s := e.DNSStats(); s.Requests != 2 || s.Total != 0 || s.DNSErrors["WRITE_FAILED"] != 1 || s.DNSErrors["BUSY"] != 1 {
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
