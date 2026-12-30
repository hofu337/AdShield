package engine

import (
	"math/rand/v2"
	"runtime"
	"runtime/debug"
	"time"
)

func sweepDelay() time.Duration { return 5*time.Minute + time.Duration(rand.IntN(31)-15)*time.Second }

type governor struct{ last time.Time }

func (g *governor) plan(now time.Time, used, budget uint64) (positive, negative int) {
	if budget == 0 || now.Sub(g.last) < time.Minute {
		return
	}
	pct := float64(used) * 100 / float64(budget)
	if pct < 70 {
		return
	}
	g.last = now
	if pct >= 85 {
		return 20, 50
	}
	return 20, 20
}
func (e *Engine) govern() {
	defer e.wg.Done()
	var g governor
	tick := time.NewTicker(10 * time.Second)
	defer tick.Stop()
	sweep := time.NewTimer(sweepDelay())
	defer sweep.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case now := <-sweep.C:
			e.cache.Trim(0, 0, now)
			sweep.Reset(sweepDelay())
		case now := <-tick.C:
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			pos, neg := g.plan(now, m.HeapInuse, e.RuleMemoryBudget())
			if pos == 0 {
				continue
			}
			e.cache.Trim(pos, neg, now)
			if neg == 50 {
				debug.FreeOSMemory()
			} else {
				runtime.GC()
			}
		}
	}
}
