package engine

import (
	"encoding/json"
	"log"
	"maps"
	"net/netip"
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
// listener cannot be measured here. Internal probes are deliberately excluded.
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
	Browser uint64
	Day     string
	Hits    map[string]uint64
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

type counts struct{ DNS, Browser, Observed uint32 }
type bucket struct {
	Time    int64
	Regions [3]counts
}

// DNSActivity is volatile evidence from the DNS listener, never inferred from
// browser reports, a neighbour entry or the historical chart on disk.
type DNSActivity struct {
	Seen     int64 `json:"seen"`
	Filtered int64 `json:"filtered"`
	Blocked  int64 `json:"blocked"`
}

func (e *Engine) DNSActivity() map[string]DNSActivity {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make(map[string]DNSActivity)
	for ip, s := range e.history {
		if ip != "" && s.activity.Seen != 0 {
			out[ip] = s.activity
		}
	}
	return out
}

type series struct {
	activity DNSActivity
	Live     [60]bucket
	Hours    [720]bucket
	Last     int64
}
type point struct {
	Time     int64  `json:"time"`
	DNS      uint64 `json:"dns"`
	Browser  uint64 `json:"browser"`
	Observed uint64 `json:"observed"`
}
type persisted struct {
	Stats   counters
	History map[string][]bucket
}

func (e *Engine) restoreStats() {
	var state persisted
	if b, err := os.ReadFile(e.path("totals.json")); err == nil {
		if json.Unmarshal(b, &state) == nil {
			e.stats = state.Stats
			now := time.Now().Unix()
			for ip, rows := range state.History {
				if !validIP(ip) || len(e.history) > 128 {
					continue
				}
				s := &series{}
				for _, b := range rows {
					if b.Time <= 0 || b.Time > now || b.Time <= now-720*3600 {
						continue
					}
					s.Hours[b.Time/3600%720] = b
					s.Last = max(s.Last, b.Time)
				}
				e.history[ip] = s
			}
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
	state := persisted{Stats: e.stats, History: map[string][]bucket{}}
	state.Stats.DNSErrors = maps.Clone(e.stats.DNSErrors)
	state.Stats.Hits = map[string]uint64{}
	for k, v := range current {
		state.Stats.Hits[k] = v
	}
	now := time.Now().Unix()
	for ip, s := range e.history {
		for _, b := range s.Hours {
			if b.Time > now-720*3600 {
				state.History[ip] = append(state.History[ip], b)
			}
		}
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
	b := e.observe
	b.Auto = p.Auto
	b.Device = p.Device
	b.Domains = slices.Clone(b.Domains)
	stats := e.dnsStatsLocked()
	ips := []string{}
	var direct, localOnly, blocked, localBlock int64
	for ip, history := range e.history {
		if ip != "" {
			addr, err := netip.ParseAddr(ip)
			if err == nil && !addr.Unmap().IsLoopback() {
				direct = max(direct, history.activity.Filtered)
				blocked = max(blocked, history.activity.Blocked)
			} else {
				localOnly = max(localOnly, history.activity.Filtered)
				localBlock = max(localBlock, history.activity.Blocked)
			}
			ips = append(ips, ip)
		}
	}
	slices.Sort(ips)
	return map[string]any{
		"lastClientDNS": direct, "lastLocalDNS": localOnly, "lastLocalBlock": localBlock, "lastClientBlock": blocked, "sampleTime": time.Now().Unix(),
		"allowed": stats.Allowed, "unmatched": stats.Unmatched, "excluded": stats.Excluded, "dnsErrors": stats.DNSErrors,
		"total": stats.Total, "requests": stats.Requests, "today": stats.Today, "browser": e.stats.Browser, "black": len(p.Black), "white": len(p.White), "subscriptions": len(p.Feeds), "updated": p.Updated, "devices": ips, "pauses": e.activePauses(time.Now().Unix()), "observe": b}
}
func region(n string) string {
	suffix := n[strings.LastIndexByte(n, '.')+1:]
	switch suffix {
	case "cn", "xn--fiqs8s", "xn--fiqz9s":
		return "cn"
	case "us", "jp", "de", "fr", "ca", "au", "kr", "uk", "ru", "sg", "br", "in", "it", "nl", "es", "nz", "pl", "ch", "se", "dk", "no", "fi", "za", "at", "be", "mx":
		return "foreign"
	default:
		return "unknown"
	}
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

func (e *Engine) account(t time.Time, ip, n string, filtered bool, d decision, failure string) {
	now := t.Unix()
	day := t.Format(time.DateOnly)
	e.mu.Lock()
	defer e.mu.Unlock()
	if day != e.stats.Day {
		e.stats.Day = day
		e.stats.Today = 0
	}
	e.stats.Requests++
	blocked, observed := 0, 0
	if failure != "" {
		e.stats.DNSErrors[failure]++
	} else if d.block {
		e.stats.Total++
		e.stats.Today++
		blocked = 1
	} else {
		if !filtered && !d.protected {
			e.stats.Excluded++
		} else if filtered && n != "" {
			if d.scoped || d.hit != "" || d.protected {
				e.stats.Allowed++
			} else {
				e.stats.Unmatched++
			}
		}
	}
	// The command-line core needs totals only. Avoid retaining client
	// addresses and allocating per-device charts or a domain log.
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
	e.appendLocked(row)
	if failure == "" && d.hit != "" {
		e.stats.Hits[d.hit]++
	}
	if filtered && failure == "" && !d.scoped {
		observed = e.capture(now, ip, n, d)
	}
	e.record(now, ip, region(n), blocked, 0, observed)
	if s := e.history[ip]; s != nil && ip != "" {
		s.activity.Seen = max(s.activity.Seen, now)
		if failure == "" && filtered && n != "" {
			s.activity.Filtered = max(s.activity.Filtered, now)
			if d.block {
				s.activity.Blocked = max(s.activity.Blocked, now)
			}
		}
	}
}
func (e *Engine) record(now int64, ip, where string, dns, web, observed int) {
	i := 2
	if where == "cn" {
		i = 0
	} else if where == "foreign" {
		i = 1
	}
	for _, key := range []string{"", ip} {
		s := e.history[key]
		if s == nil {
			limit := 128
			if e.low {
				limit = 32
			}
			if len(e.history) >= limit+1 {
				oldest := ""
				for d, row := range e.history {
					if d != "" && (oldest == "" || row.Last < e.history[oldest].Last) {
						oldest = d
					}
				}
				delete(e.history, oldest)
			}
			s = &series{}
			e.history[key] = s
		}
		s.Last = now
		if dns != 0 || web != 0 || observed != 0 {
			update := func(b *bucket, start int64) {
				if b.Time != start {
					*b = bucket{Time: start}
				}
				c := &b.Regions[i]
				c.DNS += uint32(dns)
				c.Browser += uint32(web)
				c.Observed += uint32(observed)
			}
			update(&s.Live[now/5%60], now/5*5)
			update(&s.Hours[now/3600%720], now/3600*3600)
		}
		if ip == "" {
			break
		}
	}
}
func (e *Engine) trend(r request) (any, error) {
	if !validIP(r.Device) {
		return nil, invalid
	}
	step, n := int64(5), 60
	switch r.Period {
	case "live", "":
	case "24h":
		step, n = 3600, 24
	case "7d":
		step, n = 3600*4, 42
	case "30d":
		step, n = 3600*24, 30
	default:
		return nil, invalid
	}
	start, end := 0, 3
	switch r.Region {
	case "all", "":
	case "cn":
		start, end = 0, 1
	case "foreign":
		start, end = 1, 2
	case "unknown":
		start, end = 2, 3
	default:
		return nil, invalid
	}
	points := make([]point, n)
	now := time.Now().Unix()
	dur := int64(3600)
	if step == 5 {
		dur = step
	}
	first := now/dur*dur + dur - int64(n)*step
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.history[r.Device]
	for i := range points {
		p := &points[i]
		p.Time = first + int64(i)*step
		if s == nil {
			continue
		}
		for t := p.Time; t < p.Time+step; t += dur {
			b := &s.Hours[t/3600%720]
			if step == 5 {
				b = &s.Live[t/5%60]
			}
			if b.Time != t {
				continue
			}
			for j := start; j < end; j++ {
				x := b.Regions[j]
				p.DNS += uint64(x.DNS)
				p.Browser += uint64(x.Browser)
				p.Observed += uint64(x.Observed)
			}
		}
	}
	return map[string]any{"points": points}, nil
}
