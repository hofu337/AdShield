package engine

import (
	"net"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func TestCacheTTLAndScope(t *testing.T) {
	e := new(Engine)
	q := new(dns.Msg).SetQuestion("store.example.org.", dns.TypeA)
	const client, upstream = "10.0.0.1", "192.168.0.1:53"
	slot, key := e.cacheSlot(q, client, upstream, false)
	m := chainMessage(t, dns.TypeA, "store.example.org. 3 IN CNAME target.example.net.", "target.example.net. 120 IN A 8.8.8.8")
	a := cacheAnswer(key, m)
	if slot == nil || a == nil {
		t.Fatal("valid answer skipped")
	}
	slot.Store(a)
	m.Answer[0].Header().Ttl = 500
	hit := slot.Load().lookup(key, 7, a.stored.Add(2*time.Second))
	if hit == nil || hit.Id != 7 || hit.Answer[0].Header().Ttl != 1 || hit.Answer[1].Header().Ttl != 118 {
		t.Fatal(hit)
	}
	hit.Answer[1].(*dns.A).A[0] = 10
	if a.lookup(key, 8, a.stored).Answer[1].(*dns.A).A.String() != "8.8.8.8" {
		t.Fatal("shared cache mutated")
	}
	if a.lookup(key, 7, a.stored.Add(3*time.Second)) != nil || a.lookup(key, 7, a.stored.Add(-time.Second)) != nil {
		t.Fatal("expired hit")
	}
	for _, change := range []func(*answerKey){
		func(k *answerKey) { k.tcp = true }, func(k *answerKey) { k.client = "10.0.0.2" },
		func(k *answerKey) { k.upstream = "1.1.1.1:53" }, func(k *answerKey) { k.question.Name = "other.example.org." },
		func(k *answerKey) { k.question.Qtype = dns.TypeAAAA }, func(k *answerKey) { k.udpSize = 1232 },
	} {
		changed := key
		change(&changed)
		if a.lookup(changed, 13, a.stored) != nil {
			t.Fatal("cache leaked across keys", changed)
		}
	}
	if slot, _ := e.cacheSlot(q, "", upstream, false); slot != nil {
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
		if slot, _ := e.cacheSlot(x, client, upstream, false); slot != nil {
			t.Fatal("special query cached", x)
		}
	}
}

func TestCacheRejectsUnsafeAnswers(t *testing.T) {
	const good = "store.example.org. 60 IN A 8.8.8.8"
	m := chainMessage(t, dns.TypeA, good)
	k := answerKey{question: m.Question[0]}
	for _, row := range []string{
		"store.example.org. 0 IN A 8.8.8.8",
		"store.example.org. 20 IN A 0.0.0.0",
		"store.example.org. 20 IN A 192.168.1.5",
		"store.example.org. 20 IN A 198.18.1.5",
		"store.example.org. 20 IN CNAME target.example.org.",
	} {
		if cacheAnswer(k, chainMessage(t, dns.TypeA, row)) != nil {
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
		if cacheAnswer(k, x) != nil {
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
