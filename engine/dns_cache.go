package engine

import (
	"adshield/cache"
	"adshield/netguard"
	"adshield/upstream"
	"slices"
	"strings"

	"github.com/miekg/dns"
	"golang.org/x/net/publicsuffix"
)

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

func cacheKey(q *dns.Msg, client, addr string, tcp bool) (cache.Key, bool) {
	if client == "" || len(q.Question) != 1 || q.MsgHdr != (dns.MsgHdr{Id: q.Id, RecursionDesired: true}) || len(q.Answer)+len(q.Ns) != 0 {
		return cache.Key{}, false
	}
	x := q.Question[0]
	if x.Qclass != dns.ClassINET || (x.Qtype != dns.TypeA && x.Qtype != dns.TypeAAAA) || netguard.Local(x.Name, false) {
		return cache.Key{}, false
	}
	k := cache.Key{Name: strings.ToLower(x.Name), Type: x.Qtype, Upstream: addr, TCP: tcp}
	if opt := q.IsEdns0(); opt != nil {
		k.UDP = opt.UDPSize()
		if len(q.Extra) != 1 || opt.Hdr.Name != "." || opt.Hdr.Ttl != 0 || k.UDP < 512 {
			return cache.Key{}, false
		}
		if len(opt.Option) > 0 {
			k.ECS = upstream.ECSKey(q)
			if len(opt.Option) != 1 || k.ECS == "" {
				return cache.Key{}, false
			}
		}
	} else if len(q.Extra) > 0 {
		return cache.Key{}, false
	}
	return k, true
}

// Never put a synthetic block in the negative pool. This callback only
// sees validated upstream packets, before local response filtering.
func cacheAnswer(k cache.Key, m *dns.Msg) bool {
	if len(m.Question) != 1 || !strings.EqualFold(m.Question[0].Name, k.Name) || m.Question[0].Qtype != k.Type || m.Truncated || len(m.Answer) > 12 || !plainOptions(m) || m.AuthenticatedData || m.CheckingDisabled || m.Zero || m.Len() > 1232 {
		return false
	}
	if len(m.Answer) == 0 {
		if len(m.Ns) == 0 {
			return m.Rcode == dns.RcodeNameError
		}
		soa, ok := m.Ns[0].(*dns.SOA)
		return (m.Rcode == dns.RcodeSuccess || m.Rcode == dns.RcodeNameError) && len(m.Ns) == 1 && ok && soa.Hdr.Class == dns.ClassINET && dns.IsSubDomain(soa.Hdr.Name, k.Name)
	}
	if len(m.Ns) != 0 {
		return false
	}
	var path aliasPath
	n := addressPath(m, &path)
	if n == 0 {
		return false
	}
	for _, name := range path[:n] {
		if _, icann := publicsuffix.PublicSuffix(name); !icann || strings.HasSuffix(name, ".arpa") {
			return false
		}
	}

	for _, rr := range m.Answer {
		h := rr.Header()
		if h.Class != dns.ClassINET || (h.Rrtype != k.Type && h.Rrtype != dns.TypeCNAME) ||
			h.Ttl == 0 || h.Ttl > 0x7fffffff || !slices.Contains(path[:n], strings.ToLower(strings.TrimSuffix(h.Name, "."))) {
			return false
		}

	}
	return true
}
