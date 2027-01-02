// Package cache stores unfiltered, immutable upstream messages. The caller
// re-evaluates the current policy and accounts for each request separately.
package cache

import (
	"container/list"
	"fmt"
	"hash/maphash"
	"sync"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/sync/singleflight"
)

const (
	PositiveLimit = 131072
	NegativeLimit = 65536
	staleWindow   = 30 * time.Second
)

type Key struct {
	MinTTL, MaxTTL      uint32
	Name, ECS, Upstream string
	Type, UDP           uint16
	TCP                 bool
}
type entry struct {
	key                   Key
	msg                   *dns.Msg
	saved, expires, until time.Time
}
type shard struct {
	sync.Mutex
	index map[Key]*list.Element
	lru   list.List
}
type Cache struct {
	seed       maphash.Seed
	pos        [32]shard
	neg        [16]shard
	group      singleflight.Group
	mu         sync.Mutex
	refreshing map[Key]bool
	closed     bool
	wg         sync.WaitGroup
}

func New() *Cache { return &Cache{seed: maphash.MakeSeed(), refreshing: make(map[Key]bool)} }
func (c *Cache) shards(k Key) (*shard, *shard) {
	h := maphash.Comparable(c.seed, k)
	return &c.pos[h%32], &c.neg[h%16]
}
func (s *shard) remove(el *list.Element) {
	if el != nil {
		delete(s.index, el.Value.(*entry).key)
		s.lru.Remove(el)
	}
}
func (s *shard) get(k Key, now time.Time) *entry {
	s.Lock()
	defer s.Unlock()
	el := s.index[k]
	if el == nil {
		return nil
	}
	a := el.Value.(*entry)
	if now.Before(a.saved) || !now.Before(a.until) {
		s.remove(el)
		return nil
	}
	s.lru.MoveToFront(el)
	return a
}
func (c *Cache) get(k Key, now time.Time) *entry {
	p, n := c.shards(k)
	if v := p.get(k, now); v != nil {
		return v
	}
	return n.get(k, now)
}
func negativeTTL(m *dns.Msg) uint32 {
	for _, r := range m.Ns {
		if soa, ok := r.(*dns.SOA); ok {
			return max(30, min(600, soa.Hdr.Ttl, soa.Minttl))
		}
	}
	return 120
}
func (c *Cache) put(k Key, m *dns.Msg, now time.Time) {
	p, n := c.shards(k)
	dst, limit := p, PositiveLimit/len(c.pos)
	var ttl uint32
	stale := staleWindow
	switch m.Rcode {
	case dns.RcodeNameError:
		ttl = negativeTTL(m)
		dst, limit = n, NegativeLimit/len(c.neg)
		stale = 0
	case dns.RcodeSuccess:
		ttl = k.MaxTTL
		if ttl == 0 {
			ttl = max(300, k.MinTTL)
		}
		if len(m.Answer) == 0 {
			ttl = 0
			for _, r := range m.Ns {
				if soa, ok := r.(*dns.SOA); ok {
					ttl = min(300, soa.Hdr.Ttl, soa.Minttl)
					break
				}
			}
		}
		for _, r := range m.Answer {
			ttl = min(ttl, r.Header().Ttl)
		}
	default:
		return
	}
	if ttl == 0 || m.Truncated {
		return
	}
	exp := now.Add(time.Duration(ttl) * time.Second)
	a := &entry{k, m.Copy(), now, exp, exp.Add(stale)}
	// Writers always lock positive first. A response can change from
	// NXDOMAIN to NOERROR and vice versa without leaving an older twin.
	p.Lock()
	n.Lock()
	defer p.Unlock()
	defer n.Unlock()
	p.remove(p.index[k])
	n.remove(n.index[k])
	if dst.index == nil {
		dst.index = make(map[Key]*list.Element)
	}
	if dst.lru.Len() >= limit {
		dst.remove(dst.lru.Back())
	}
	dst.index[k] = dst.lru.PushFront(a)
}
func (a *entry) reply(q *dns.Msg, now time.Time) *dns.Msg {
	m := a.msg.Copy()
	m.Id = q.Id
	m.Question[0] = q.Question[0]
	age := uint32(max(0, now.Sub(a.saved)/time.Second))
	for _, section := range [][]dns.RR{m.Answer, m.Ns} {
		for _, r := range section {
			h := r.Header()
			if !now.Before(a.expires) {
				h.Ttl = 0
			} else {
				h.Ttl -= min(h.Ttl, age)
			}
		}
	}
	return m
}

type Load func(*dns.Msg) (*dns.Msg, string)
type result struct {
	msg     *dns.Msg
	failure string
}

func (c *Cache) fetch(k Key, q *dns.Msg, load Load, valid func(*dns.Msg) bool) (*dns.Msg, string) {
	key := fmt.Sprintf("%q/%d/%q/%q/%d/%t/%d/%d", k.Name, k.Type, k.ECS, k.Upstream, k.UDP, k.TCP, k.MinTTL, k.MaxTTL)
	v, _, _ := c.group.Do(key, func() (any, error) {
		now := time.Now()
		if a := c.get(k, now); a != nil && now.Before(a.expires) {
			return result{a.reply(q, now), ""}, nil
		}
		m, fail := load(q)
		if fail == "" && m != nil && valid(m) {
			// Never alter NXDOMAIN, NODATA, zero TTL or authenticated data.
			if (k.MinTTL != 0 || k.MaxTTL != 0) && m.Rcode == dns.RcodeSuccess && !m.AuthenticatedData && len(m.Answer) > 0 {
				m = m.Copy()
				for _, r := range m.Answer {
					h := r.Header()
					if h.Ttl == 0 {
						continue
					}
					h.Ttl = max(h.Ttl, k.MinTTL)
					if k.MaxTTL != 0 {
						h.Ttl = min(h.Ttl, k.MaxTTL)
					}
				}
			}
			c.put(k, m, time.Now())
		}
		return result{m, fail}, nil
	})
	r := v.(result)
	if r.msg == nil {
		return nil, r.failure
	}
	m := r.msg.Copy()
	m.Id = q.Id
	if len(m.Question) == 1 {
		m.Question[0] = q.Question[0]
	}
	return m, r.failure
}
func (c *Cache) Resolve(k Key, q *dns.Msg, load Load, valid func(*dns.Msg) bool) (*dns.Msg, string) {
	now := time.Now()
	a := c.get(k, now)
	if a == nil {
		return c.fetch(k, q, load, valid)
	}
	if !now.Before(a.expires) {
		c.mu.Lock()
		if !c.closed && !c.refreshing[k] && len(c.refreshing) < 8 {
			c.refreshing[k] = true
			c.wg.Add(1)
			go func(copyQ *dns.Msg) {
				defer c.wg.Done()
				defer func() { c.mu.Lock(); delete(c.refreshing, k); c.mu.Unlock() }()
				c.fetch(k, copyQ, load, valid)
			}(q.Copy())
		}
		c.mu.Unlock()
	}
	return a.reply(q, now), ""
}
func (c *Cache) Close() { c.mu.Lock(); c.closed = true; c.mu.Unlock(); c.wg.Wait() }

// Trim evicts the cold tail of each shard. A zero percentage only purges
// expired entries, preserving the short positive refresh window.
func (c *Cache) Trim(positive, negative int, now time.Time) {
	for i, set := range [][]shard{c.pos[:], c.neg[:]} {
		percent := max(0, min(100, []int{positive, negative}[i]))
		for j := range set {
			s := &set[j]
			s.Lock()
			if percent == 0 {
				for _, el := range s.index {
					if !now.Before(el.Value.(*entry).until) {
						s.remove(el)
					}
				}
			} else {
				count := (s.lru.Len()*percent + 99) / 100
				for range count {
					s.remove(s.lru.Back())
				}
			}
			if s.lru.Len() == 0 {
				s.index = nil
			}
			s.Unlock()
		}
	}
}
