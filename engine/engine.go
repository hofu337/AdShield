// Package engine implements the standalone DNS policy service.
// Based in part on esp32-c3-adblock (Copyright (c) 2026 zed, MIT).
package engine

import (
	"adshield/cache"
	"adshield/netguard"
	"adshield/upstream"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

var invalid = errors.New("invalid")

type Engine struct {
	journal      *journal
	draining     atomic.Bool
	routes       routes
	trustRelay   atomic.Bool
	dir          string
	ctx          context.Context
	cancel       context.CancelFunc
	wg           sync.WaitGroup
	stop         sync.Once
	servers      []*dns.Server
	cache        *cache.Cache
	required     atomic.Int32
	serving      atomic.Int32
	listenerLost chan struct{}
	probeMu      sync.Mutex
	probe        atomic.Pointer[diagnosticRequest]
	listen       netip.AddrPort // guarded by tx
	flightMu     sync.Mutex
	flights      map[dns.Question]int
	trial        atomic.Value
	advisor      atomic.Value
	pauses       atomic.Pointer[map[string]int64]
	advice       chan []string
	slots        chan struct{}
	low          bool
	ruleBudget   uint64
	core         bool
	// tx serializes configuration commits. The DNS path reads immutable
	// snapshots and never waits on storage, downloads or model requests.
	tx          sync.Mutex
	live        atomic.Pointer[policy]
	updates     chan string
	refreshHint atomic.Bool
	mu          sync.Mutex
	stats       counters
	observe     batch
	learn       []learned
	recent      map[string]observationStamp
	log         []entry
	next, limit int
	progress    map[string]string
	retries     map[string]retryState
	history     map[string]*series
	undo        map[string]ruleDelta
}
type policy struct {
	Bypass        bypassList
	upstream      string // The administrator owns this setting, never imported from policy backups.
	labels        []string
	aiLimit       int
	Clients       map[string]clientRules `json:",omitempty"`
	Black         map[string]Rule
	White         map[string]Rule
	Feeds         []feed
	unified       *index
	local         *index
	uniqueDomains int
	enabled       uint64
	scopedFeeds   uint64

	Auto    bool
	Device  string
	Updated int64
}
type Rule struct {
	Domain     string `json:"domain"`
	Source     string `json:"source"`
	Created    int64  `json:"created"`
	Hits       uint64 `json:"hits"`
	Enabled    bool   `json:"enabled"`
	Subdomains bool   `json:"subdomains"`
	Expires    int64  `json:"expires"`
	Batch      string `json:"batch"`
}
type request struct {
	Kind, Action, Device, Period, Region, Old, Search, Category, Batch, ID, Name, URL string
	Enabled, Subdomains, Auto, Confirm                                                bool
	Count, Offset, Limit, Seconds                                                     int
	Domains                                                                           []string
	Expires                                                                           int64
}

func token() string { var b [10]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func validIP(ip string) bool {
	a, err := netip.ParseAddr(ip)
	return ip == "" || (err == nil && a.Zone() == "")
}
func parseUpstream(s string, listen netip.AddrPort) (string, error) {
	if s == "" {
		return "", nil
	}
	err := upstream.Validate(s, func(addr string) error {
		if addr == listen.String() {
			return errors.New("上游不能指向自身监听地址")
		}
		return netguard.ValidateUpstream(addr)
	})
	return s, err
}
func newPolicy() *policy {
	return &policy{Bypass: bypassList{[]string{}, []string{}}, Black: map[string]Rule{}, White: map[string]Rule{}, Auto: true, Feeds: defaults()}
}
func New(dir, upstream string) (*Engine, error) {
	return newEngine(dir, upstream, false)
}

// NewCore uses only explicit local rules. Load both files before binding DNS.
func NewCore(dir, upstream string) (*Engine, error) {
	return newEngine(dir, upstream, true)
}

func newEngine(dir, upstream string, core bool) (*Engine, error) {
	upstream, err := parseUpstream(upstream, netip.AddrPort{})
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	e := &Engine{cache: cache.New(), core: core, dir: dir, undo: map[string]ruleDelta{}, recent: map[string]observationStamp{}, limit: 1000, history: map[string]*series{}, progress: map[string]string{}, retries: map[string]retryState{}, updates: make(chan string, 20), advice: make(chan []string, 2)}
	e.ruleBudget = detectBudget()
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		var kb uint64
		if _, err = fmt.Sscanf(string(b), "MemTotal: %d", &kb); err == nil && kb <= 262144 {
			e.low = true
			e.limit = 300
		}
	}
	capacity := 128
	if e.low {
		capacity = 32
	}
	e.listenerLost = make(chan struct{}, 1)
	e.slots = make(chan struct{}, capacity)
	e.trial.Store("")
	p := newPolicy()
	if core {
		p.Feeds, p.Auto = nil, false
	} else if b, err := os.ReadFile(e.path("policy.json")); err == nil {
		if err = json.Unmarshal(b, &p); err != nil {
			return nil, err
		}
		if err = e.validate(p); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	p.upstream = upstream
	p.reindex()
	e.live.Store(p)
	e.pauses.Store(&map[string]int64{})
	e.restoreStats()
	e.ctx, e.cancel = context.WithCancel(context.Background())
	if err = e.configurePool(upstream); err != nil {
		e.cancel()
		return nil, err
	}
	e.wg.Add(1)
	go e.govern()
	if !core {
		e.journal = newJournal(dir)
		e.wg.Add(3)
		go e.maintain()
		go e.refresh()
		go e.analyze()
	}
	return e, nil
}
func (e *Engine) path(base string) string { return filepath.Join(e.dir, base) }
func (e *Engine) Configure(trial string, limit int) {
	if validIP(trial) {
		e.trial.Store(trial)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if limit >= 100 && limit <= 5000 && limit != e.limit {
		prev := e.logsLocked(request{})
		if len(prev) > limit {
			prev = prev[:limit]
		}
		slices.Reverse(prev)
		e.log = prev
		e.limit = limit
		e.next = 0
	}
}
func (e *Engine) SetUpstream(addr string) error {
	e.tx.Lock()
	defer e.tx.Unlock()
	addr, err := parseUpstream(addr, e.listen)
	if err != nil {
		return err
	}
	if err = e.configurePool(addr); err != nil {
		return err
	}
	p := *e.live.Load()
	p.upstream = addr
	e.live.Store(&p)
	return nil
}
func (e *Engine) SetAdvisor(f func([]string) string) { e.advisor.Store(f) }
func (e *Engine) Running() bool {
	want := e.required.Load()
	return want > 0 && e.serving.Load() == want
}
func (e *Engine) Close() {
	e.stop.Do(func() {
		e.tx.Lock()
		e.draining.Store(true)
		e.tx.Unlock()
		for _, s := range e.servers {
			_ = s.Shutdown()
		}
		e.cancel()
		e.wg.Wait()
		e.cache.Close()
		e.routes.Lock()
		if e.routes.pool != nil {
			e.routes.pool.Close()
		}
		e.routes.Unlock()
		e.flushLearned()
		e.saveStats()
		e.mu.Lock()
		j := e.journal
		e.journal = nil
		e.mu.Unlock()
		if j != nil {
			close(j.pending)
			<-j.done
		}
	})
}
func (e *Engine) Backup() json.RawMessage { b, _ := json.Marshal(e.live.Load()); return b }
func (e *Engine) Restore(b json.RawMessage) error {
	e.tx.Lock()
	defer e.tx.Unlock()
	var p policy
	if err := json.Unmarshal(b, &p); err != nil {
		return invalid
	}
	old := e.live.Load()
	p.labels, p.aiLimit, p.local = old.labels, old.aiLimit, old.local
	p.upstream = old.upstream
	if err := e.validate(&p); err != nil {
		return err
	}
	if err := e.commit(&p); err != nil {
		return err
	}
	e.undo = map[string]ruleDelta{}
	e.pauses.Store(&map[string]int64{})
	e.mu.Lock()
	e.observe = batch{}
	e.learn = nil
	e.recent = map[string]observationStamp{}
	e.progress = map[string]string{}
	clear(e.retries)
	e.refreshHint.Store(false)
	e.mu.Unlock()
	e.due()
	return nil
}
func (e *Engine) validate(p *policy) error {
	if p == nil || !validClients(p.Clients) || p.Black == nil || p.White == nil || !validIP(p.Device) || len(p.Black)+len(p.White) > 50000 || len(p.Feeds) > 16 {
		return invalid
	}
	bypass, err := p.Bypass.normalize()
	if err != nil {
		return err
	}
	p.Bypass = bypass
	for _, m := range []map[string]Rule{p.Black, p.White} {
		for name, r := range m {
			if name == "" || name != r.Domain || host(name) != name || r.Batch == "" || len(r.Batch) > 64 || strings.ContainsAny(r.Batch, "\r\n\x00") || (r.Source != "manual" && r.Source != "subscription" && r.Source != "protected") || r.Source != "manual" && r.Subdomains {
				return invalid
			}
		}
	}
	ids := map[string]bool{}
	urls := map[string]bool{}
	_, maxRows := e.limits()
	total := 0
	// During startup or restore build directly into a single index.
	p.unified = new(index)
	for i := range p.Feeds {
		f := &p.Feeds[i]
		if f.ID == "" || len(f.ID) > 40 || strings.ContainsAny(f.ID, "\r\n\x00") || ids[f.ID] || urls[f.URL] || len(f.Modified)+len(f.ETag) > 32768 || strings.ContainsAny(f.Modified+f.ETag, "\x00\r\n") || !validFeed(f.Name, f.URL) {
			return invalid
		}
		ids[f.ID] = true
		urls[f.URL] = true
		names, err := e.loadSnapshot(f)
		if err != nil {
			if errors.Is(err, errRuleBudget) && e.live.Load() != nil {
				return err
			}
			// Local caches are disposable. A migrated backup schedules a fresh download.
			f.reset()
			e.Log("error", "subscription cache unavailable "+f.ID)
		}
		total += f.Count
		if total > 2*maxRows {
			return invalid
		}
		if len(names) > 0 || f.match != nil {
			f.idx = p.unified
			f.mask = 1 << i
			p.unified.add(names, f.mask)
		}
	}
	p.unified.finish()
	p.reindex()
	return nil
}
func (p *policy) clone() *policy {
	c := *p
	c.Black = maps.Clone(p.Black)
	c.White = maps.Clone(p.White)
	c.Feeds = slices.Clone(p.Feeds)
	return &c
}
func writeAtomic(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	if dir, err := os.Open(filepath.Dir(path)); err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return nil
}
func (e *Engine) commit(p *policy) error {
	if p.unified == nil || !slices.Equal(e.live.Load().Feeds, p.Feeds) {
		p.reindex()
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	if err = writeAtomic(e.path("policy.json"), b); err != nil {
		return err
	}
	e.live.Store(p)
	return nil
}
func (e *Engine) Action(op string, data json.RawMessage) (any, error) {
	var r request
	if len(data) > 0 && json.Unmarshal(data, &r) != nil {
		return nil, invalid
	}
	switch op {
	case "bypass":
		return e.editBypass(r.Action, data)
	case "clientRules":
		return e.editClient(r, data)
	case "rules":
		return e.rules(r)
	case "rule":
		if r.Action == "add" {
			var opt struct{ Enabled *bool }
			if json.Unmarshal(data, &opt) != nil {
				return nil, invalid
			}
			if opt.Enabled == nil {
				r.Enabled = true
			}
		}
		return struct{}{}, e.change(r)
	case "subscriptions":
		return e.subscriptions(), nil
	case "subscription":
		return struct{}{}, e.subscription(r)
	case "pause":
		return struct{}{}, e.pause(r)
	case "stats":
		return e.summary(), nil
	case "trend":
		return e.trend(r)
	case "observe":
		return struct{}{}, e.observation(r)
	case "logs":
		e.mu.Lock()
		defer e.mu.Unlock()
		return map[string]any{"items": e.logsLocked(r)}, nil
	case "clearLogs":
		e.mu.Lock()
		e.log = nil
		e.next = 0
		e.mu.Unlock()
	case "browserHit":
		if r.Count < 1 || r.Count > 100000 || !validIP(r.Device) {
			return nil, invalid
		}
		e.mu.Lock()
		e.stats.Browser += uint64(r.Count)
		e.record(time.Now().Unix(), r.Device, "unknown", 0, r.Count, 0)
		e.mu.Unlock()
	default:
		return nil, invalid
	}
	return struct{}{}, nil
}
func (p *policy) list(kind string) map[string]Rule {
	switch kind {
	case "white":
		return p.White
	case "black":
		return p.Black
	}
	return nil
}
func (e *Engine) rules(r request) (any, error) {
	if r.Offset < 0 || r.Limit < 0 || r.Limit > 1000 {
		return nil, invalid
	}
	if r.Limit == 0 {
		r.Limit = 100
	}
	p := e.live.Load()
	rs := p.list(r.Kind)
	if rs == nil {
		return nil, invalid
	}
	names := []string{}
	search := strings.ToLower(r.Search)
	for n := range rs {
		if strings.Contains(n, search) {
			names = append(names, n)
		}
	}
	slices.Sort(names)
	out := []Rule{}
	e.mu.Lock()
	for i := r.Offset; i < len(names) && len(out) < r.Limit; i++ {
		x := rs[names[i]]
		x.Hits = e.stats.Hits[x.Batch+" "+x.Domain]
		out = append(out, x)
	}
	e.mu.Unlock()
	return map[string]any{"items": out, "total": len(names)}, nil
}

// Keep the most recent administrator edit per list as an inverse delta.
// Never roll back unrelated later changes by replacing the whole policy.
type ruleDelta struct {
	id            string
	before, after map[string]Rule
}

func (e *Engine) change(r request) error {
	e.tx.Lock()
	defer e.tx.Unlock()
	p := e.live.Load().clone()
	rs := p.list(r.Kind)
	if rs == nil || len(r.Domains) > 10000 {
		return invalid
	}
	now := time.Now().Unix()
	delta := ruleDelta{token(), map[string]Rule{}, map[string]Rule{}}
	undo := e.undo[r.Kind]
	if r.Action == "undo" && undo.id != "" && (r.Batch == "" || r.Batch == undo.id) {
		for key, expected := range undo.after {
			if rs[key] != expected {
				return errors.New("conflict")
			}
		}
		for key, old := range undo.before {
			if old.Domain == "" {
				delete(rs, key)
			} else {
				rs[key] = old
			}
		}
		r.Batch = undo.id
	} else if r.Action == "undo" {
		if r.Batch == "" {
			return invalid
		}
		found := false
		for d, v := range rs {
			if v.Batch == r.Batch {
				delete(rs, d)
				found = true
			}
		}
		if !found {
			return invalid
		}
	} else {
		if len(r.Domains) == 0 {
			return invalid
		}
		if r.Action == "edit" {
			old := host(r.Old)
			if _, ok := rs[old]; !ok || len(r.Domains) != 1 {
				return invalid
			}
			delete(rs, old)
		}
		id := delta.id
		for _, v := range r.Domains {
			d := host(v)
			if d == "" {
				return invalid
			}
			x, ok := rs[d]
			switch r.Action {
			case "delete":
				delete(rs, d)
			case "toggle":
				if !ok {
					return invalid
				}
				x.Enabled = r.Enabled
				rs[d] = x
			case "add", "edit":
				if r.Expires < 0 || (r.Expires > 0 && r.Expires <= now) {
					return invalid
				}
				if ok && x.Source == "manual" && x.Enabled && (x.Expires == 0 || x.Expires > now) {
					if r.Action == "edit" {
						return invalid
					}
					continue
				}
				rs[d] = Rule{Domain: d, Source: "manual", Created: now, Batch: id, Enabled: r.Enabled, Subdomains: r.Subdomains, Expires: r.Expires}
			default:
				return invalid
			}
		}
	}
	if len(p.Black)+len(p.White) > 50000 {
		return invalid
	}
	if r.Action != "undo" {
		prior := e.live.Load().list(r.Kind)
		record := func(key string) {
			if prior[key] != rs[key] {
				delta.before[key] = prior[key]
				delta.after[key] = rs[key]
			}
		}
		if r.Action == "edit" {
			record(host(r.Old))
		}
		for _, name := range r.Domains {
			record(host(name))
		}
		if len(delta.before) == 0 {
			return nil
		}
		r.Batch = delta.id
	}
	p.Updated = now
	if err := e.commit(p); err != nil {
		return err
	}
	if r.Action != "undo" {
		e.undo[r.Kind] = delta
	} else if undo.id == r.Batch {
		delete(e.undo, r.Kind)
	}
	e.Log(r.Kind, fmt.Sprintf("%s %d %s", r.Action, len(r.Domains), r.Batch))
	return nil
}

// A temporary pause bypasses filtering and observation only. It never drops a
// client or changes DNS/DHCP. It expires on its own and resets on restart.
func (e *Engine) activePauses(now int64) map[string]int64 {
	out := maps.Clone(*e.pauses.Load())
	for k, v := range out {
		if v <= now {
			delete(out, k)
		}
	}
	return out
}
func (e *Engine) pause(r request) error {
	if r.Seconds < 0 || r.Seconds > 86400 {
		return invalid
	}
	key := r.Device
	if key == "" {
		key = "all"
	} else {
		addr, err := netip.ParseAddr(key)
		if err != nil || !local(addr) || addr.Zone() != "" {
			return invalid
		}
		key = addr.Unmap().String()
	}
	e.tx.Lock()
	defer e.tx.Unlock()
	now := time.Now().Unix()
	pauses := e.activePauses(now)
	if r.Seconds == 0 {
		delete(pauses, key)
	} else {
		pauses[key] = now + int64(r.Seconds)
	}
	if len(pauses) > 129 {
		return invalid
	}
	e.pauses.Store(&pauses)
	e.Log("config", fmt.Sprintf("pause %s %d", key, r.Seconds))
	return nil
}
func (e *Engine) filterClient(ip string, loopback bool, now int64) bool {
	trial := e.trial.Load().(string)
	if trial != "" && trial != ip && !loopback {
		return false
	}
	p := *e.pauses.Load()
	return p["all"] <= now && p[ip] <= now
}

// SetPolicyData applies signed, bounded data only. It never enables a model
// or adds a domain to a list. The existing subscription must still match.
func (e *Engine) SetPolicyData(kind string, labels []string, limit int) {
	e.tx.Lock()
	defer e.tx.Unlock()
	p := e.live.Load().clone()
	switch kind {
	case "recognition":
		p.labels = slices.Clone(labels)
		p.refreshMembership()
	case "ai":
		if limit < 0 || limit > 32 {
			return
		}
		p.aiLimit = limit
	default:
		return
	}
	e.live.Store(p)
}
