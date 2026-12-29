package engine

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

type evidence uint8

const (
	pending evidence = iota + 1
	listed
	confirmed
)

type observationStamp struct {
	until int64
	level evidence
}

type batch struct {
	Auto       bool     `json:"auto"`
	Active     bool     `json:"active"`
	Device     string   `json:"device"`
	Started    int64    `json:"started"`
	Last       int64    `json:"last"`
	Captured   int      `json:"captured"`
	Ads        int      `json:"ads"`
	Normal     int      `json:"normal"`
	AddedBlack int      `json:"addedBlack"`
	AddedWhite int      `json:"addedWhite"`
	Duplicates int      `json:"duplicates"`
	Pending    int      `json:"pending"`
	Domains    []string `json:"domains"`
	id         string
	seen       map[string]evidence
	candidates []string
}
type learned struct{ domain, batch, source string }

func (e *Engine) startLocked(now int64) {
	e.observe = batch{Active: true, Started: now, Last: now, id: token(), seen: map[string]evidence{}}
	e.logLocked("observe", "start "+e.observe.id)
}
func (e *Engine) stopLocked() {
	b := &e.observe
	if !b.Active {
		return
	}
	b.Active = false
	b.seen = nil
	if len(b.candidates) > 0 {
		select {
		case e.advice <- b.candidates:
		default:
			e.logLocked("ai", "queue busy")
		}
	}
	b.candidates = nil
	e.logLocked("observe", "stop "+b.id)
}
func (e *Engine) tickLocked(now int64) {
	b := &e.observe
	if b.Active && (now-b.Last >= 60 || now-b.Started >= 600) {
		e.stopLocked()
	}
}
func (e *Engine) observation(r request) error {
	switch r.Action {
	case "start", "stop", "mark":
		e.mu.Lock()
		defer e.mu.Unlock()
		switch r.Action {
		case "start":
			if !e.observe.Active {
				e.startLocked(time.Now().Unix())
			}
		case "stop":
			e.stopLocked()
		case "mark":
			e.refreshHint.Store(true)
			e.logLocked("observe", "mark "+e.observe.id)
		}
	case "auto", "device":
		e.tx.Lock()
		defer e.tx.Unlock()
		p := e.live.Load().clone()
		if r.Action == "auto" {
			p.Auto = r.Auto
		} else {
			if !validIP(r.Device) {
				return invalid
			}
			p.Device = r.Device
		}
		if err := e.commit(p); err != nil {
			return err
		}
		e.mu.Lock()
		if !p.Auto || r.Action == "device" {
			e.stopLocked()
		}
		e.logLocked("observe", fmt.Sprintf("auto=%t device=%s", p.Auto, p.Device))
		e.mu.Unlock()
	case "undo":
		e.tx.Lock()
		defer e.tx.Unlock()
		e.mu.Lock()
		id := e.observe.id
		if id == "" {
			e.mu.Unlock()
			return invalid
		}
		e.observe.candidates = nil
		e.stopLocked()
		e.learn = slices.DeleteFunc(e.learn, func(a learned) bool { return a.batch == id })
		e.mu.Unlock()
		p := e.live.Load().clone()
		for _, m := range []map[string]Rule{p.White, p.Black} {
			for d, x := range m {
				if x.Batch == id && x.Source != "manual" {
					delete(m, d)
				}
			}
		}
		p.Updated = time.Now().Unix()
		if err := e.commit(p); err != nil {
			return err
		}
		e.Log("observe", "undo "+id)
	default:
		return invalid
	}
	return nil
}

// Only candidate hostnames with an advertising-specific label on a registered
// public suffix are eligible for advice. Never attach IPs or query metadata.
func eligible(n string) bool {
	if !adLabel(n) || sensitive(n) || len(n) > 100 || strings.Count(n, ".") > 3 {
		return false
	}
	_, icann := publicsuffix.PublicSuffix(n)
	if !icann || strings.HasSuffix(n, ".arpa") {
		return false
	}
	// Drop arbitrary tenant labels and identifiers. Only a short approved
	// advertisement label directly below a registrable host is eligible.
	first, rest, _ := strings.Cut(n, ".")
	root, err := publicsuffix.EffectiveTLDPlusOne(n)
	return err == nil && rest == root && !strings.Contains(first, "-")
}
func (e *Engine) capture(now int64, ip, n string, d decision) int {
	p := e.live.Load()
	if n == "" || (p.Device != "" && p.Device != ip) {
		return 0
	}
	original := n
	if d.alias != "" {
		// The query name may be a legitimate site whose DNS changes
		// dynamically. Never learn that name from its CNAME target.
		n = d.alias
	}
	e.tickLocked(now)
	b := &e.observe
	if !b.Active && !p.Auto {
		return 0
	}
	level := pending
	if d.protected || d.trusted {
		level = confirmed
	} else if d.subscribed {
		level = listed
	}
	old := b.seen[n]
	prior := e.recent[n]
	if d.hit != "" || old >= level || (prior.until > now && prior.level >= level) {
		if b.Active {
			b.Duplicates++
		}
		return 0
	}
	if !b.Active {
		e.startLocked(now)
	}
	if old == 0 {
		if len(b.seen) >= 4096 {
			return 0
		}
		if d.alias != "" {
			e.logLocked("observe", "CNAME "+original+" -> "+n)
		}
		b.Captured++
		b.Last = now
	} else if old == pending {
		// A newly available subscription can resolve a pending domain.
		// Do not restart the idle timer or send stale candidates to AI.
		b.Pending--
		remove := func(s string) bool { return s == n }
		b.Domains = slices.DeleteFunc(b.Domains, remove)
		b.candidates = slices.DeleteFunc(b.candidates, remove)
	}
	b.seen[n] = level
	if prior.until != 0 || len(e.recent) < 8192 {
		e.recent[n] = observationStamp{now + 3600, level}
	}
	kind := ""
	switch {
	case d.protected:
		b.Normal++
		kind = "protected"
	case d.subscribed:
		if old != listed {
			b.Ads++
		}
		if d.trusted {
			kind = "subscription"
		}
	default:
		b.Pending++
		if len(b.Domains) < 100 {
			b.Domains = append(b.Domains, n)
		}
		// Ask the existing worker for an earlier conditional refresh.
		// No candidate name or query metadata is sent to a feed.
		if !sensitive(n) && (adLabel(n) || dedicatedAdHost(n)) {
			e.refreshHint.Store(true)
		}
		budget := 32
		if e.low {
			budget = 8
		}
		if p.aiLimit > 0 {
			budget = min(budget, p.aiLimit)
		}
		if len(b.candidates) < budget && eligible(n) {
			b.candidates = append(b.candidates, n)
		}
	}
	if kind != "" && len(e.learn) < 1024 {
		e.learn = append(e.learn, learned{n, b.id, kind})
	}
	if old != 0 {
		return 0
	}
	return 1
}

// Coalesce automatic writes to reduce flash wear. Subscription matches and
// exact protected endpoints already take effect on the first packet.
func (e *Engine) flushLearned() {
	e.tx.Lock()
	defer e.tx.Unlock()
	e.mu.Lock()
	updates := e.learn
	e.learn = nil
	e.mu.Unlock()
	if len(updates) == 0 {
		return
	}
	p := e.live.Load().clone()
	now := time.Now().Unix()
	added := []learned{}
	for _, item := range updates {
		name := item.domain
		if _, ok := p.Black[name]; ok {
			continue
		}
		if _, ok := p.White[name]; ok {
			continue
		}
		if len(p.Black)+len(p.White) >= 50000 {
			break
		}
		d := p.decide(name, now)
		r := Rule{Domain: name, Source: item.source, Created: now, Batch: item.batch, Enabled: true}
		switch {
		case item.source == "protected" && d.protected:
			p.White[name] = r
		case item.source == "subscription" && d.trusted && d.block:
			p.Black[name] = r
		default:
			continue
		}
		added = append(added, item)
	}
	if len(added) == 0 {
		return
	}
	p.Updated = now
	if err := e.commit(p); err != nil {
		e.Log("error", "observation commit failed")
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, item := range added {
		kind := "white"
		if item.source == "subscription" {
			kind = "black"
		}
		if item.batch == e.observe.id {
			if kind == "black" {
				e.observe.AddedBlack++
			} else {
				e.observe.AddedWhite++
			}
		}
		e.logLocked(kind, item.source+" "+item.domain+" "+item.batch)
	}
}
func (e *Engine) analyze() {
	defer e.wg.Done()
	for {
		select {
		case <-e.ctx.Done():
			return
		case names := <-e.advice:
			fn, _ := e.advisor.Load().(func([]string) string)
			if fn != nil {
				// A pending candidate may have been listed or protected
				// while this batch was queued behind a slow provider.
				p := e.live.Load()
				now := time.Now().Unix()
				names = slices.DeleteFunc(names, func(n string) bool {
					d := p.decide(n, now)
					return d.hit != "" || d.block || d.protected || !eligible(n)
				})
				if len(names) == 0 {
					continue
				}
				if p.aiLimit > 0 {
					names = names[:min(len(names), p.aiLimit)]
				}
				if msg := fn(names); msg != "" {
					e.Log("ai", msg)
				}
			}
		}
	}
}
func (e *Engine) maintain() {
	defer e.wg.Done()
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	last := time.Now()
	for {
		select {
		case <-e.ctx.Done():
			return
		case now := <-ticker.C:
			e.mu.Lock()
			e.tickLocked(now.Unix())
			if now.Unix()%60 == 0 {
				for k, stamp := range e.recent {
					if stamp.until <= now.Unix() {
						delete(e.recent, k)
					}
				}
			}
			have := len(e.learn) > 0
			e.mu.Unlock()
			if have {
				e.flushLearned()
			}
			if now.Sub(last) >= 15*time.Minute {
				last = now
				e.saveStats()
			}
		}
	}
}
