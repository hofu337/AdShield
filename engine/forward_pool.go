package engine

import (
	"adshield/netguard"
	"adshield/upstream"
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

type routes struct {
	options atomic.Pointer[ResolverOptions]
	sync.RWMutex
	spec string
	pool *upstream.Pool
}

// Build before swapping. A writer waits for bounded in-flight exchanges,
// then closes idle sessions and cancels health probes on the old pool.
func (e *Engine) configurePool(spec string) error {
	r := &e.routes
	r.Lock()
	defer r.Unlock()
	if r.spec == spec {
		return nil
	}
	p, err := upstream.New(spec, netguard.ValidateUpstream)
	if err != nil {
		return err
	}
	if r.pool != nil {
		r.pool.Close()
	}
	r.pool, r.spec = p, spec
	if e.Running() {
		p.Start(e.ctx)
	}
	return nil
}

func (e *Engine) route(ctx context.Context, spec string, q *dns.Msg, tcp bool) (*dns.Msg, string) {
	r := &e.routes
	r.RLock()
	defer r.RUnlock()
	if r.spec == spec && r.pool != nil {
		return r.pool.Exchange(ctx, q, tcp)
	}
	// The caller captured a policy immediately before a reload. Never send
	// this request to a different resolver under the old cache key.
	p, err := upstream.New(spec, netguard.ValidateUpstream)
	if err != nil {
		return nil, "TRANSPORT"
	}
	defer p.Close()
	return p.Exchange(ctx, q, tcp)
}
func (e *Engine) ProbeUpstream() *dns.Msg {
	spec := e.live.Load().upstream
	if spec == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(e.ctx, 2*time.Second)
	defer cancel()
	m, _ := e.route(ctx, spec, new(dns.Msg).SetQuestion("example.com.", dns.TypeA), false)
	return m
}
