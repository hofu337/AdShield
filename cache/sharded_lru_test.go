package cache

import (
	"github.com/miekg/dns"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func fixture() (Key, *dns.Msg, *dns.Msg) {
	q := new(dns.Msg).SetQuestion("store.example.org.", dns.TypeA)
	m := new(dns.Msg).SetReply(q)
	a, _ := dns.NewRR("store.example.org. 3 IN A 8.8.8.8")
	m.Answer = []dns.RR{a}
	return Key{Name: q.Question[0].Name, Type: dns.TypeA}, q, m
}
func TestTTLAndScope(t *testing.T) {
	c := New()
	k, q, m := fixture()
	now := time.Now()
	c.put(k, m, now)
	m.Answer[0].Header().Ttl = 99
	hit := c.get(k, now).reply(q, now.Add(2*time.Second))
	if hit.Id != q.Id || hit.Answer[0].Header().Ttl != 1 {
		t.Fatal(hit)
	}
	hit.Answer[0].Header().Ttl = 99
	if c.get(k, now).reply(q, now).Answer[0].Header().Ttl != 3 {
		t.Fatal("shared mutation")
	}
	for _, field := range []func(*Key){func(v *Key) { v.ECS = "8.8.8.0/24" }, func(v *Key) { v.Type++ }, func(v *Key) { v.Name += "a" }, func(v *Key) { v.TCP = true }, func(v *Key) { v.Upstream = "b" }, func(v *Key) { v.UDP++ }} {
		x := k
		field(&x)
		if c.get(x, now) != nil {
			t.Fatal(x)
		}
	}
	if c.get(k, now.Add(34*time.Second)) != nil {
		t.Fatal("unbounded stale")
	}
}
func TestNXDOMAINAndNODATA(t *testing.T) {
	c := New()
	k, _, m := fixture()
	now := time.Now()
	c.put(k, m, now)
	m.Rcode = dns.RcodeNameError
	m.Answer = nil
	if negativeTTL(m) != 120 {
		t.Fatal("default TTL")
	}
	soa := &dns.SOA{Hdr: dns.RR_Header{Ttl: 750, Rrtype: dns.TypeSOA}}
	m.Ns = []dns.RR{soa}
	for _, row := range [][2]uint32{{0, 30}, {100, 100}, {900, 600}} {
		soa.Minttl = row[0]
		if negativeTTL(m) != row[1] {
			t.Fatal(row)
		}
	}
	soa.Hdr.Ttl = 42
	c.put(k, m, now)
	if c.get(k, now).msg.Rcode != dns.RcodeNameError || c.get(k, now.Add(42*time.Second)) != nil {
		t.Fatal("NXDOMAIN stale or duplicate")
	}
	m.Rcode = dns.RcodeSuccess
	c.put(k, m, now)
	p, n := c.shards(k)
	if p.get(k, now) == nil || n.get(k, now) != nil {
		t.Fatal("NODATA wrong pool")
	}
	c.Trim(0, 0, now.Add(time.Minute*2))
	if p.lru.Len() != 0 {
		t.Fatal("sweep")
	}
}
func TestSingleflightAndStale(t *testing.T) {
	c := New()
	defer c.Close()
	k, q, m := fixture()
	var loads atomic.Int32
	var wg sync.WaitGroup
	valid := func(*dns.Msg) bool { return true }
	load := func(*dns.Msg) (*dns.Msg, string) { loads.Add(1); time.Sleep(20 * time.Millisecond); return m, "" }
	for i := range 32 {
		wg.Go(func() {
			x := q.Copy()
			x.Id = uint16(i)
			r, err := c.Resolve(k, x, load, valid)
			if err != "" || r.Id != x.Id {
				t.Error(i)
			}
		})
	}
	wg.Wait()
	if loads.Load() != 1 {
		t.Fatal(loads.Load())
	}
	c.put(k, m, time.Now().Add(-5*time.Second))
	for range 12 {
		r, _ := c.Resolve(k, q, load, valid)
		if r.Answer[0].Header().Ttl != 0 {
			t.Fatal("not stale")
		}
	}
	c.Close()
	if loads.Load() != 2 || c.get(k, time.Now()).saved.Before(time.Now().Add(-time.Second)) {
		t.Fatal("refresh", loads.Load())
	}
}

func TestPositiveTTLPolicy(t *testing.T) {
	c := New()
	defer c.Close()
	k, q, m := fixture()
	load := func(*dns.Msg) (*dns.Msg, string) { return m, "" }
	accept := func(*dns.Msg) bool { return true }
	k.MinTTL = 1200
	out, _ := c.Resolve(k, q, load, accept)
	if out.Answer[0].Header().Ttl != 1200 || m.Answer[0].Header().Ttl != 3 || c.get(k, time.Now().Add(600*time.Second)) == nil {
		t.Fatal("minimum or shared mutation")
	}
	k.MinTTL, k.MaxTTL = 0, 1
	out, _ = c.Resolve(k, q, load, accept)
	if out.Answer[0].Header().Ttl != 1 || c.get(k, time.Now().Add(35*time.Second)) != nil {
		t.Fatal("maximum or old generation hit")
	}
}
