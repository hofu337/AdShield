package engine

import (
	"encoding/json"
	"log"
	"maps"
	"os"
	"slices"
	"strings"
	"time"
)

type entry struct {
	Time     int64  `json:"time"`
	Category string `json:"category"`
	Message  string `json:"message"`
	Domain   string `json:"domain,omitempty"`
	Alias    string `json:"alias,omitempty"`
	Source   string `json:"source,omitempty"`
}

// DNSCounters counts completed listener requests. Traffic bypassing the
// listener cannot be measured here.
type DNSCounters struct {
	Requests  uint64            `json:"requests"`
	Total     uint64            `json:"total"`
	Today     uint64            `json:"today"`
	Allowed   uint64            `json:"allowed"`
	Unmatched uint64            `json:"unmatched"`
	Excluded  uint64            `json:"excluded"`
	DNSErrors map[string]uint64 `json:"dnsErrors"`
}
type counters struct {
	DNSCounters
	Day  string
	Hits map[string]uint64
}

func (e *Engine) dnsStatsLocked() DNSCounters {
	s := e.stats.DNSCounters
	s.DNSErrors = maps.Clone(s.DNSErrors)
	if time.Now().Format(time.DateOnly) != e.stats.Day {
		s.Today = 0
	}
	return s
}

func (e *Engine) DNSStats() DNSCounters {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.dnsStatsLocked()
}

type persisted struct {
	Stats counters
}

func (e *Engine) restoreStats() {
	var state persisted
	if b, err := os.ReadFile(e.path("totals.json")); err == nil {
		if json.Unmarshal(b, &state) == nil {
			e.stats = state.Stats
		} else {
			e.Log("error", "invalid totals file")
		}
	}
	if e.stats.DNSErrors == nil {
		e.stats.DNSErrors = map[string]uint64{}
	}
	if e.stats.Hits == nil {
		e.stats.Hits = map[string]uint64{}
	}
}
func (e *Engine) saveStats() {
	e.statsWrite.Lock()
	defer e.statsWrite.Unlock()
	e.mu.Lock()
	p := e.live.Load()
	current := map[string]uint64{}
	for _, rs := range []map[string]Rule{p.White, p.Black} {
		for _, r := range rs {
			key := r.Batch + " " + r.Domain
			if hits := e.stats.Hits[key]; hits != 0 {
				current[key] = hits
			}
		}
	}
	e.stats.Hits = current
	state := persisted{Stats: e.stats}
	state.Stats.DNSErrors = maps.Clone(e.stats.DNSErrors)
	state.Stats.Hits = map[string]uint64{}
	for k, v := range current {
		state.Stats.Hits[k] = v
	}
	e.mu.Unlock()
	b, err := json.Marshal(state)
	if err != nil || writeAtomic(e.path("totals.json"), b) != nil {
		e.Log("error", "cannot write totals")
	}
}
func (e *Engine) logLocked(category, msg string) {
	e.appendLocked(entry{Time: time.Now().Unix(), Category: category, Message: msg})
}
func (e *Engine) appendLocked(row entry) {
	if len(row.Message) > 512 {
		row.Message = row.Message[:512]
	}
	// Keep per-query browsing history in the volatile ring. Persist only
	// operational and audit events, never DNS payloads.
	if j := e.journal; j != nil && (row.Category == "audit" || row.Category == "system" || row.Category == "network" || row.Category == "error" && !strings.HasPrefix(row.Message, "dns ")) {
		select {
		case j.pending <- row:
		default:
			if row.Category == "audit" {
				log.Print("audit ", row.Message)
			}
		}
	}
	if len(e.log) < e.limit {
		e.log = append(e.log, row)
		return
	}
	e.log[e.next] = row
	e.next = (e.next + 1) % e.limit
}
func (e *Engine) Log(category, msg string) { e.mu.Lock(); e.logLocked(category, msg); e.mu.Unlock() }
func (e *Engine) logsLocked(r request) []entry {
	rows := []entry{}
	search := strings.ToLower(r.Search)
	for i := len(e.log) - 1; i >= 0; i-- {
		row := e.log[(i+e.next)%len(e.log)]
		if (r.Category == "" || r.Category == row.Category) && strings.Contains(strings.ToLower(row.Message), search) {
			rows = append(rows, row)
		}
	}
	return rows
}
func (e *Engine) LoadedDomains() int { return e.live.Load().uniqueDomains }
func (e *Engine) summary() any {
	p := e.live.Load()
	e.mu.Lock()
	defer e.mu.Unlock()
	stats := e.dnsStatsLocked()
	ips := []string{}
	for ip := range e.clientsSeen {
		ips = append(ips, ip)
	}
	slices.Sort(ips)
	return map[string]any{
		"allowed": stats.Allowed, "unmatched": stats.Unmatched, "excluded": stats.Excluded, "dnsErrors": stats.DNSErrors,
		"total": stats.Total, "requests": stats.Requests, "today": stats.Today, "black": len(p.Black), "white": len(p.White), "subscriptions": len(p.Feeds), "updated": p.Updated, "devices": ips, "pauses": e.activePauses(time.Now().Unix())}
}

var dnsReasons = map[string]string{
	"NO_UPSTREAM":    "未配置上游，普通域名暂时无法解析，请手动设置上游",
	"TIMEOUT":        "上游超时，请检查 DNS 上游和网络连通性",
	"REFUSED":        "上游拒绝查询，请核对访问权限",
	"SERVFAIL":       "上游解析失败，请检查上游服务器",
	"BUSY":           "并发已满或同名请求过多，请检查 DNS 转发环路",
	"TRANSPORT":      "上游通信失败，请核对地址、端口及传输协议",
	"INVALID_REPLY":  "上游响应与查询不符，已丢弃",
	"UPSTREAM_ERROR": "上游返回其他错误，请检查 DNS 响应码",
	"WRITE_FAILED":   "无法向客户端发送响应，请检查连接",
}

func (e *Engine) account(t time.Time, ip, n string, filtered bool, d decision, failure string, elapsed ...time.Duration) {
	now := t.Unix()
	day := t.Format(time.DateOnly)
	e.mu.Lock()
	defer e.mu.Unlock()
	cfg := e.live.Load().tracking()
	collect := e.core || cfg.Statistics && !ignored(cfg.statNames, n) && !ignored(cfg.statNames, d.alias)
	if cfg.Anonymize {
		ip = anonymize(ip)
	}
	if collect {
		if day != e.stats.Day {
			e.stats.Day = day
			e.stats.Today = 0
		}
		e.stats.Requests++
		if failure != "" {
			e.stats.DNSErrors[failure]++
		} else if d.block {
			e.stats.Total++
			e.stats.Today++
		} else {
			if !filtered && !d.protected {
				e.stats.Excluded++
			} else if filtered && n != "" {
				if d.hit != "" || d.protected {
					e.stats.Allowed++
				} else {
					e.stats.Unmatched++
				}
			}
		}
	}
	// The command-line core needs totals only. Avoid retaining client
	// addresses or a domain log.
	if e.core {
		return
	}
	row := entry{Time: now, Category: "dns", Domain: n, Alias: d.alias, Source: d.source, Message: ip + " " + n}
	if failure != "" {
		row.Category = "error"
		row.Message = "dns " + failure + " " + ip + " " + n + " " + dnsReasons[failure]
	} else if d.block {
		row.Category = "block"
		if d.alias != "" {
			row.Message += " -> " + d.alias
		}
	}
	if cfg.QueryLog && !ignored(cfg.logNames, n) && !ignored(cfg.logNames, d.alias) {
		e.appendLocked(row)
	}
	if failure == "" && d.hit != "" {
		e.stats.Hits[d.hit]++
	}
	if filtered && failure == "" && d.hit == "" && (d.trusted || d.protected) {
		if d.alias != "" {
			n = d.alias
		}
		if e.confirmed == nil {
			e.confirmed = map[string]bool{}
		}
		if len(e.confirmed) < 1024 {
			e.confirmed[n] = d.protected
		}
	}
	if !collect {
		return
	}
	duration := time.Duration(-1)
	if len(elapsed) > 0 {
		duration = elapsed[0]
	}
	e.recordMetric(now, ip, n, d, failure != "", duration)
	if ip == "" {
		return
	}
	if _, ok := e.clientsSeen[ip]; !ok && len(e.clientsSeen) >= 128 {
		var oldest string
		for key, seen := range e.clientsSeen {
			if oldest == "" || seen < e.clientsSeen[oldest] {
				oldest = key
			}
		}
		delete(e.clientsSeen, oldest)
	}
	e.clientsSeen[ip] = max(now, e.clientsSeen[ip])
}
func (e *Engine) persistTotals() {
	defer e.wg.Done()
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	flush := time.NewTicker(30 * time.Second)
	defer flush.Stop()
	samples := time.NewTicker(5 * time.Second)
	defer samples.Stop()
	previous := readRX(time.Now())
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			e.saveStats()
		case <-flush.C:
			e.flushConfirmed()
			e.mu.Lock()
			e.pruneLogs(time.Now().Unix(), false)
			e.pruneMetrics(time.Now().Unix())
			e.mu.Unlock()
		case now := <-samples.C:
			next := readRX(now)
			e.sampleRX(previous, next)
			previous = next
		}
	}
}
