package engine

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestCacheTTLAndScope(t *testing.T) {

	q := new(dns.Msg).SetQuestion("store.example.org.", dns.TypeA)
	const client, upstream = "10.0.0.1", "192.168.0.1:53"
	if _, ok := cacheKey(q, client, upstream, false); !ok {
		t.Fatal("normal query skipped")
	}
	if _, ok := cacheKey(q, "", upstream, false); ok {
		t.Fatal("diagnostic cached")
	}
	for _, mutate := range []func(*dns.Msg){
		func(x *dns.Msg) { x.SetEdns0(1232, true) },
		func(x *dns.Msg) { x.SetEdns0(1232, false); x.IsEdns0().Option = []dns.EDNS0{&dns.EDNS0_SUBNET{}} },
		func(x *dns.Msg) { x.CheckingDisabled = true },
		func(x *dns.Msg) { x.AuthenticatedData = true },
		func(x *dns.Msg) { x.RecursionDesired = false },
		func(x *dns.Msg) { x.Question[0].Qtype = dns.TypeTXT },
	} {
		x := q.Copy()
		mutate(x)
		if _, ok := cacheKey(x, client, upstream, false); ok {
			t.Fatal("special query cached", x)
		}
	}
}

func TestCacheRejectsUnsafeAnswers(t *testing.T) {
	const good = "store.example.org. 60 IN A 8.8.8.8"
	m := chainMessage(t, dns.TypeA, good)
	k, _ := cacheKey(new(dns.Msg).SetQuestion(m.Question[0].Name, dns.TypeA), "client", "upstream", false)
	for _, row := range []string{
		"store.example.org. 0 IN A 8.8.8.8",
		"store.example.org. 20 IN A 0.0.0.0",
		"store.example.org. 20 IN A 192.168.1.5",
		"store.example.org. 20 IN A 198.18.1.5",
		"store.example.org. 20 IN CNAME target.example.org.",
	} {
		if cacheAnswer(k, chainMessage(t, dns.TypeA, row)) {
			t.Fatal(row)
		}
	}
	for _, mutate := range []func(*dns.Msg){
		func(x *dns.Msg) { x.Question[0].Name = "router.lan."; x.Answer[0].Header().Name = "router.lan." },
		func(x *dns.Msg) { x.Answer = nil },
		func(x *dns.Msg) { x.Truncated = true },
		func(x *dns.Msg) { x.Rcode = dns.RcodeServerFailure },
		func(x *dns.Msg) { x.SetEdns0(1232, true) },
		func(x *dns.Msg) { x.Ns = x.Answer },
		func(x *dns.Msg) {
			x.Answer = append(x.Answer, dns.Copy(x.Answer[0]))
			x.Answer[1].Header().Name = "other.example.org."
		},
		func(x *dns.Msg) {
			for len(x.Answer) < 13 {
				x.Answer = append(x.Answer, x.Answer[0])
			}
		},
	} {
		x := m.Copy()
		mutate(x)
		if cacheAnswer(k, x) {
			t.Fatal("unsafe answer cached", x)
		}
	}
}

// Use a real loopback upstream to distinguish cache hits from local blocks.
func cacheUpstream(t testing.TB) (string, *atomic.Int32) {
	t.Helper()
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	count := new(atomic.Int32)
	ready := make(chan struct{})
	s := &dns.Server{PacketConn: pc, NotifyStartedFunc: func() { close(ready) }, Handler: dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
		count.Add(1)
		m := new(dns.Msg).SetReply(q)
		h := dns.RR_Header{Name: q.Question[0].Name, Rrtype: q.Question[0].Qtype, Class: dns.ClassINET, Ttl: 120}
		if h.Rrtype == dns.TypeAAAA {
			m.Answer = []dns.RR{&dns.AAAA{Hdr: h, AAAA: net.ParseIP("2606:4700:4700::1111")}}
		} else {
			m.Answer = []dns.RR{&dns.A{Hdr: h, A: net.IPv4(8, 8, 8, 8)}}
		}
		if h.Name == "store.example.org." {
			alias := h
			alias.Rrtype = dns.TypeCNAME
			m.Answer[0].Header().Name = "ads.example.net."
			m.Answer = append(m.Answer, &dns.CNAME{Hdr: alias, Target: "ads.example.net."})
		}
		_ = w.WriteMsg(m)
	})}
	go func() { _ = s.ActivateAndServe() }()
	t.Cleanup(func() { _ = s.Shutdown() })
	select {
	case <-ready:
	case <-time.After(time.Second):
		t.Fatal("DNS upstream startup")
	}
	return pc.LocalAddr().String(), count
}

func TestCacheLivePolicyAndProbes(t *testing.T) {
	addr, calls := cacheUpstream(t)
	e := fresh(t)
	e.SetUpstream(addr)
	if err := e.startAt("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	w := &clientWriter{from: &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 2000}}
	query := func(name string, kind uint16, block bool) {
		t.Helper()
		q := new(dns.Msg).SetQuestion(name, kind)
		e.ServeDNS(w, q)
		m := w.msg
		if m == nil || len(m.Answer) == 0 || m.Id != q.Id {
			t.Fatal(m)
		}
		isBlock := false
		switch a := m.Answer[0].(type) {
		case *dns.A:
			isBlock = a.A.IsUnspecified()
		case *dns.AAAA:
			isBlock = a.AAAA.IsUnspecified()
		default:
			t.Fatal(m)
		}
		if isBlock != block {
			t.Fatal(m)
		}
	}
	query("store.example.org.", dns.TypeAAAA, false)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["ads.example.net"]}`)
	query("store.example.org.", dns.TypeAAAA, true)
	send(t, e, "rule", `{"kind":"white","action":"add","domains":["ads.example.net"]}`)
	query("store.example.org.", dns.TypeAAAA, false)
	send(t, e, "rule", `{"kind":"black","action":"add","domains":["store.example.org"]}`)
	query("store.example.org.", dns.TypeAAAA, true)
	query("example.com.", dns.TypeA, false)
	query("example.com.", dns.TypeA, false)
	if calls.Load() != 2 {
		t.Fatal("cache misses", calls.Load())
	}
	if m, _ := e.DiagnosticQuery(false, dns.TypeA, time.Second); m == nil || calls.Load() != 3 {
		t.Fatal("diagnostic did not reach upstream")
	}
	if s := e.summary().(map[string]any); s["requests"] != uint64(6) || s["total"] != uint64(2) {
		t.Fatal("cache bypassed accounting", s)
	}
	second, other := cacheUpstream(t)
	e.SetUpstream(second)
	query("example.com.", dns.TypeA, false)
	if other.Load() != 1 {
		t.Fatal("upstream change ignored")
	}
}

func BenchmarkDNSForward(b *testing.B) {
	addr, _ := cacheUpstream(b)
	e, err := New(b.TempDir(), addr)
	if err != nil {
		b.Fatal(err)
	}
	defer e.Close()
	q := new(dns.Msg).SetQuestion("example.org.", dns.TypeA)
	for _, mode := range []string{"upstream", "cache"} {
		b.Run(mode, func(b *testing.B) {
			client := ""
			if mode == "cache" {
				client = "10.0.0.1"
			}
			if m, failure := e.forward(q, false, client, addr); m == nil || failure != "" {
				b.Fatal("warmup")
			}
			b.ReportAllocs()
			for b.Loop() {
				if m, failure := e.forward(q, false, client, addr); m == nil || failure != "" {
					b.Fatal("query failed")
				}
			}
		})
	}
}

func TestECSCacheAcrossClients(t *testing.T) {
	e := fresh(t)
	addr, count := cacheUpstream(t)
	if err := e.SetUpstream(addr); err != nil {
		t.Fatal(err)
	}
	for _, ip := range []string{"8.8.8.1", "8.8.8.2", "8.8.9.2"} {
		q := new(dns.Msg).SetQuestion("example.org.", dns.TypeA).SetEdns0(1232, false)
		q.IsEdns0().Option = []dns.EDNS0{&dns.EDNS0_SUBNET{Code: dns.EDNS0SUBNET, Family: 1, SourceNetmask: 32, Address: net.ParseIP(ip)}}
		if m, fail := e.forward(q, false, ip, addr); m == nil || fail != "" {
			t.Fatal(fail)
		}
	}
	if count.Load() != 2 {
		t.Fatal(count.Load())
	}
}
