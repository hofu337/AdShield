package engine

import (
	"github.com/miekg/dns"
)

// ResolverOptions changes only local query processing. Validation and
// publication occur once per UI change, never during a DNS lookup.
type ResolverOptions struct {
	Cache  bool   `json:"cache"`
	MinTTL uint32 `json:"minTTL"`
	MaxTTL uint32 `json:"maxTTL"`
	DNSSEC bool   `json:"dnssec"`
	IPv6   bool   `json:"ipv6"`
}

func (o ResolverOptions) Valid() bool {
	return o.MaxTTL <= 86400 && o.MinTTL <= 86400 && (o.MaxTTL == 0 || o.MinTTL <= o.MaxTTL)
}

func (e *Engine) ConfigureResolver(o ResolverOptions) error {
	if !o.Valid() {
		return invalid
	}
	e.routes.options.Store(&o)
	return nil
}

func (e *Engine) resolverOptions() ResolverOptions {
	if o := e.routes.options.Load(); o != nil {
		return *o
	}
	return ResolverOptions{Cache: true, IPv6: true}
}

// Request authenticated data from the administrator's validating resolver.
// This is not local signature verification. Never modify DNSSEC replies or
// replay them from the unauthenticated A/AAAA cache.
func (e *Engine) forward(q *dns.Msg, tcp bool, client, addr string) (*dns.Msg, string) {
	o := e.resolverOptions()
	if !o.IPv6 && q.Question[0].Qtype == dns.TypeAAAA {
		r := new(dns.Msg).SetReply(q)
		r.RecursionAvailable = true
		return r, ""
	}
	if addr == "" {
		return nil, "NO_UPSTREAM"
	}
	if o.DNSSEC {
		req := q.Copy()
		req.AuthenticatedData = true
		req.CheckingDisabled = false
		if opt := req.IsEdns0(); opt != nil {
			opt.SetDo()
		} else {
			req.SetEdns0(1232, true)
		}
		r, code := e.exchange(req, tcp, addr)
		if opt := q.IsEdns0(); r != nil && !q.AuthenticatedData && (opt == nil || !opt.Do()) {
			r.AuthenticatedData = false
		}
		return r, code
	}
	if !o.Cache {
		return e.exchange(q, tcp, addr)
	}
	k, ok := cacheKey(q, client, addr, tcp)
	if !ok {
		return e.exchange(q, tcp, addr)
	}
	k.MinTTL, k.MaxTTL = o.MinTTL, o.MaxTTL
	return e.cache.Resolve(k, q, func(request *dns.Msg) (*dns.Msg, string) {
		return e.exchange(request, tcp, addr)
	}, func(m *dns.Msg) bool { return cacheAnswer(k, m) })
}
