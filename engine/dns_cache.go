package engine

import (
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
	"golang.org/x/net/publicsuffix"
)

// Entries hold immutable, unfiltered upstream answers. A collision evicts an
// entry, never matches it. The normal request, response and accounting paths
// still run for every cache hit.
type dnsCache [256]atomic.Pointer[cachedAnswer]

type answerKey struct {
	question         dns.Question
	client, upstream string
	udpSize          uint16
	tcp              bool
}

type cachedAnswer struct {
	key      answerKey
	stored   time.Time
	lifetime time.Duration
	reply    *dns.Msg
}

// Allow only plain EDNS0. DNSSEC, ECS, cookies and all other extended
// options need a fresh exchange and must never be replayed to another query.
func plainOptions(m *dns.Msg) bool {
	if len(m.Extra) == 0 {
		return true
	}
	opt, ok := m.Extra[0].(*dns.OPT)
	return len(m.Extra) == 1 && ok && opt.Hdr.Name == "." && opt.Hdr.Ttl == 0 &&
		opt.UDPSize() >= 512 && len(opt.Option) == 0
}

func (e *Engine) cacheSlot(q *dns.Msg, client, addr string, tcp bool) (*atomic.Pointer[cachedAnswer], answerKey) {
	if client == "" || len(q.Question) != 1 || q.MsgHdr != (dns.MsgHdr{Id: q.Id, RecursionDesired: true}) ||
		len(q.Answer)+len(q.Ns) != 0 || !plainOptions(q) {
		return nil, answerKey{}
	}
	question := q.Question[0]
	if question.Qclass != dns.ClassINET || (question.Qtype != dns.TypeA && question.Qtype != dns.TypeAAAA) {
		return nil, answerKey{}
	}
	k := answerKey{question: question, client: client, upstream: addr, tcp: tcp}
	if opt := q.IsEdns0(); opt != nil {
		k.udpSize = opt.UDPSize()
	}
	count := len(e.cache)
	if e.low {
		count /= 4
	}
	h := fnv40(question.Name) ^ fnv40(client) ^ uint64(question.Qtype)
	return &e.cache[h&uint64(count-1)], k
}

func (a *cachedAnswer) lookup(k answerKey, id uint16, now time.Time) *dns.Msg {
	if a == nil || a.key != k {
		return nil
	}
	age := now.Sub(a.stored)
	if age < 0 || age >= a.lifetime {
		return nil
	}
	m := a.reply.Copy()
	m.Id = id
	for _, rr := range m.Answer {
		rr.Header().Ttl -= uint32(age / time.Second)
	}
	return m
}

// Expire the complete response at its shortest TTL. Do not retain partial
// aliases, unrelated records, synthetic addresses or private namespaces.
func cacheAnswer(k answerKey, m *dns.Msg) *cachedAnswer {
	if len(m.Answer) == 0 || len(m.Answer) > 12 || len(m.Ns) != 0 || !plainOptions(m) ||
		m.AuthenticatedData || m.CheckingDisabled || m.Zero || m.Len() > 1232 {
		return nil
	}
	var path aliasPath
	n := addressPath(m, &path)
	if n == 0 {
		return nil
	}
	for _, name := range path[:n] {
		if _, icann := publicsuffix.PublicSuffix(name); !icann || strings.HasSuffix(name, ".arpa") ||
			strings.HasSuffix(name, ".adshield-check.example.com") {
			return nil
		}
	}
	lifetime := 5 * time.Minute
	for _, rr := range m.Answer {
		h := rr.Header()
		if h.Class != dns.ClassINET || (h.Rrtype != k.question.Qtype && h.Rrtype != dns.TypeCNAME) ||
			h.Ttl == 0 || h.Ttl > 0x7fffffff || !slices.Contains(path[:n], strings.ToLower(strings.TrimSuffix(h.Name, "."))) {
			return nil
		}
		lifetime = min(lifetime, time.Duration(h.Ttl)*time.Second)
	}
	return &cachedAnswer{k, time.Now(), lifetime, m.Copy()}
}
