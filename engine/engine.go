// Package engine implements the standalone DNS policy service.
// Based in part on esp32-c3-adblock (Copyright (c) 2026 zed, MIT).
package engine

import (
	"context"
	"github.com/miekg/dns"
	"sync"
	"sync/atomic"
)

type Engine struct {
	dir          string
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	stop         sync.Once
	servers      []*dns.Server
	listenerLost chan struct{}
	cache        dnsCache
	slots        chan struct{}
	flightMu     sync.Mutex
	flights      map[dns.Question]int
	tx           sync.Mutex
	live         atomic.Pointer[policy]
	mu           sync.Mutex
	stats        DNSCounters
}

func New(dir string) (*Engine, error) {
	e := &Engine{dir: dir, slots: make(chan struct{}, 128), listenerLost: make(chan struct{}, 1)}
	e.stats.DNSErrors = make(map[string]uint64)
	if err := e.Reload(); err != nil {
		return nil, err
	}
	e.ctx, e.cancel = context.WithCancel(context.Background())
	return e, nil
}

func (e *Engine) ListenerLost() <-chan struct{} { return e.listenerLost }
func (e *Engine) Close() {
	e.stop.Do(func() {
		e.cancel()
		for _, s := range e.servers {
			_ = s.Shutdown()
		}
		e.wg.Wait()
	})
}

func (e *Engine) Settings() (listen string, forward bool, allow, block int) {
	p := e.live.Load()
	return p.listen, p.upstream != "", p.allow, p.block
}
