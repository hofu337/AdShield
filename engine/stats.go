package engine

import "maps"

// In-memory, per-process counters. Packets never received are not observable.
type DNSCounters struct {
	Requests  uint64            `json:"requests"`
	Total     uint64            `json:"total"`
	Allowed   uint64            `json:"allowed"`
	Unmatched uint64            `json:"unmatched"`
	DNSErrors map[string]uint64 `json:"dnsErrors"`
}

func (e *Engine) DNSStats() DNSCounters {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.stats
	s.DNSErrors = maps.Clone(s.DNSErrors)
	return s
}
func (e *Engine) account(result uint64, failure string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stats.Requests++
	switch {
	case failure != "":
		e.stats.DNSErrors[failure]++
	case result == localBlock:
		e.stats.Total++
	case result == localAllow:
		e.stats.Allowed++
	default:
		e.stats.Unmatched++
	}
}
