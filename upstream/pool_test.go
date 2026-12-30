package upstream

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func testPool(t *testing.T, spec string) *Pool {
	t.Helper()
	p, err := New(spec, permitTestAddr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

// Replace only the dialer. Each request still goes through DNS wire packing,
// transaction ID checks, deadline handling and the response policy.
func onPipe(p *peer, f func(string, *dns.Msg) *dns.Msg) {
	p.dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
		client, server := net.Pipe()
		go func() {
			defer server.Close()
			conn := &dns.Conn{Conn: server}
			q, err := conn.ReadMsg()
			if err != nil {
				return
			}
			if m := f(network, q); m != nil {
				_ = conn.WriteMsg(m)
			}
		}()
		return client, nil
	}
}

func TestFORMERRBackoff(t *testing.T) {
	p := testPool(t, "1.1.1.1,8.8.8.8")
	var attempts atomic.Int32
	onPipe(p.peers[0], func(_ string, q *dns.Msg) *dns.Msg {
		n := attempts.Add(1)
		if opt := q.IsEdns0(); opt == nil || !opt.Do() || opt.UDPSize() != packetSize {
			t.Errorf("EDNS changes %v", opt)
		}
		m := new(dns.Msg).SetReply(q)
		if n == 1 {
			if ECSKey(q) != "8.8.8.0/24" {
				t.Errorf("ECS not masked %v", q)
			}
			m.Rcode = dns.RcodeFormatError
			m.Question = nil
		} else if n <= 3 {
			if len(q.IsEdns0().Option) != 0 {
				t.Errorf("leaked ECS %v", q)
			}
		} else {
			m.Extra = q.Extra
		}
		return m
	})
	onPipe(p.peers[1], func(_ string, q *dns.Msg) *dns.Msg { t.Error("unnecessary failover"); return nil })
	q := subnetQuery("8.8.8.199", 32)
	q.IsEdns0().SetUDPSize(65535)
	q.IsEdns0().SetDo()
	for range 2 {
		m, code := p.Exchange(t.Context(), q, false)
		if code != "" || m.Id != q.Id {
			t.Fatal(code, m)
		}
	}
	remaining := time.Until(time.Unix(0, p.peers[0].noECSUntil.Load()))
	if attempts.Load() != 3 || remaining > time.Hour || remaining < time.Hour-time.Minute || p.peers[1].noECSUntil.Load() != 0 {
		t.Fatal(attempts.Load(), remaining)
	}
	p.peers[0].noECSUntil.Store(time.Now().Add(-time.Second).UnixNano())
	m, code := p.Exchange(t.Context(), q, false)
	if code != "" || m.IsEdns0() == nil || len(m.IsEdns0().Option) != 0 || q.IsEdns0().UDPSize() != 65535 || q.IsEdns0().Option[0].(*dns.EDNS0_SUBNET).SourceNetmask != 32 {
		t.Fatal(m, q, code)
	}
}

func TestRegionalFailoverAndRecovery(t *testing.T) {
	p := testPool(t, "[8.0.0.0/8]@1.1.1.1,[8.8.8.0/24]@9.9.9.9,8.8.8.8")
	var calls [3]atomic.Int32
	var failed atomic.Bool
	failed.Store(true)
	for i, peer := range p.peers {
		onPipe(peer, func(_ string, q *dns.Msg) *dns.Msg {
			calls[i].Add(1)
			m := new(dns.Msg).SetReply(q)
			if q.Question[0].Qtype == dns.TypeNS {
				if q.Question[0].Name != "." || len(q.Extra) != 0 {
					t.Error("probe leaked client data")
				}
			} else if i == 2 && len(q.IsEdns0().Option) != 0 {
				t.Error("private ECS not removed")
			}
			if i == 1 && failed.Load() {
				m.Rcode = dns.RcodeServerFailure
			}
			return m
		})
	}
	query := func(ip string) {
		t.Helper()
		if m, c := p.Exchange(t.Context(), subnetQuery(ip, 32), false); c != "" || m.Rcode != dns.RcodeSuccess {
			t.Fatal(m, c)
		}
	}
	query("8.8.8.1")
	query("8.8.8.3")
	query("100.70.1.4")
	if calls[0].Load() != 2 || calls[1].Load() != 1 || calls[2].Load() != 1 {
		t.Fatal("CIDR selection or health demotion failed")
	}
	failed.Store(false)
	p.probe(t.Context())
	query("8.8.8.2")
	if calls[0].Load() != 3 || calls[1].Load() != 3 || calls[2].Load() != 2 {
		t.Fatal("probe did not restore most specific route")
	}
}

func TestErrorClassificationAndFallback(t *testing.T) {
	q := new(dns.Msg).SetQuestion("www.example.", dns.TypeA)
	if _, c := testPool(t, "").Exchange(t.Context(), q, false); c != "NO_UPSTREAM" {
		t.Fatal(c)
	}
	p := testPool(t, "1.1.1.1")
	onPipe(p.peers[0], func(network string, m *dns.Msg) *dns.Msg {
		m.Response = true
		m.Truncated = network == "udp"
		return m
	})
	if m, c := p.Exchange(t.Context(), q, false); c != "" || m.Truncated || m.Id != q.Id {
		t.Fatal(m, c)
	}
	for _, tc := range []struct {
		rcode int
		code  string
	}{
		{dns.RcodeRefused, "REFUSED"}, {dns.RcodeServerFailure, "SERVFAIL"}, {dns.RcodeNameError, ""}, {dns.RcodeNotImplemented, "UPSTREAM_ERROR"},
	} {
		onPipe(p.peers[0], func(_ string, q *dns.Msg) *dns.Msg { return new(dns.Msg).SetRcode(q, tc.rcode) })
		if m, c := p.Exchange(t.Context(), q, true); c != tc.code || m == nil || m.Id != q.Id || m.Rcode != tc.rcode {
			t.Fatal(m, c)
		}
	}
	onPipe(p.peers[0], func(_ string, m *dns.Msg) *dns.Msg {
		m.Response = true
		m.Question[0].Name = "wrong.test."
		return m
	})
	if m, c := p.Exchange(t.Context(), q, false); m != nil || c != "INVALID_REPLY" {
		t.Fatal(m, c)
	}
	p.peers[0].dial = func(ctx context.Context, _, _ string) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if m, c := p.Exchange(ctx, q, false); m != nil || c != "TIMEOUT" {
		t.Fatal(m, c)
	}
	p.peers[0].dial = func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("offline") }
	if m, c := p.Exchange(t.Context(), q, false); m != nil || c != "TRANSPORT" {
		t.Fatal(m, c)
	}
}

func TestStopProbesAndDrain(t *testing.T) {
	p := testPool(t, "1.1.1.1,8.8.8.8")
	for _, peer := range p.peers {
		onPipe(peer, func(_ string, q *dns.Msg) *dns.Msg { return new(dns.Msg).SetReply(q) })
	}
	p.Start(t.Context())
	q := new(dns.Msg).SetQuestion("www.example.", dns.TypeAAAA)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			p.Start(t.Context())
			if _, c := p.Exchange(t.Context(), q, false); c != "" && c != "TRANSPORT" {
				t.Error(c)
			}
		})
	}
	p.Close()
	wg.Wait()
	if _, c := p.Exchange(t.Context(), q, false); c != "TRANSPORT" {
		t.Fatal(c)
	}
}
