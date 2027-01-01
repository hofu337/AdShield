package engine

import "time"

// Coalesce writes, retaining no history of unknown queries. Recheck against
// the latest snapshot so an exception added since the query always wins.
func (e *Engine) flushConfirmed() {
	e.tx.Lock()
	defer e.tx.Unlock()
	e.mu.Lock()
	batch := e.confirmed
	e.confirmed = nil
	e.mu.Unlock()
	if len(batch) == 0 {
		return
	}
	p := e.live.Load().clone()
	now := time.Now().Unix()
	changed := false
	for n, allow := range batch {
		if n == "" || len(p.Black)+len(p.White) >= 50000 {
			continue
		}
		if _, ok := p.Black[n]; ok {
			continue
		}
		if _, ok := p.White[n]; ok {
			continue
		}
		d := p.decide(n, now)
		r := Rule{Domain: n, Created: now, Enabled: true, Batch: token()}
		switch {
		case allow && d.protected && protected[n]:
			r.Source = "protected"
			p.White[n] = r
		case !allow && d.block && d.trusted:
			r.Source = "subscription"
			p.Black[n] = r
		default:
			continue
		}
		changed = true
	}
	if changed {
		p.Updated = now
		if err := e.commit(p); err != nil {
			e.Log("error", "已确认名单保存失败，保留现有名单")
		}
	}
}
