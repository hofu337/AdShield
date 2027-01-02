package engine

import (
	"encoding/json"
	"net/netip"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Tracking struct {
	QueryLog            bool   `json:"queryLog"`
	Anonymize           bool   `json:"anonymize"`
	LogDays             int    `json:"logDays"`
	Statistics          bool   `json:"statistics"`
	RetentionHours      int    `json:"retentionHours"`
	IgnoreLogs          string `json:"ignoreLogs"`
	IgnoreStats         string `json:"ignoreStats"`
	logNames, statNames map[string]bool
}

func defaultTracking() *Tracking {
	return &Tracking{QueryLog: true, LogDays: 1, Statistics: true, RetentionHours: 24}
}

func (p *policy) tracking() *Tracking {
	if p.Tracking == nil {
		return defaultTracking()
	}
	return p.Tracking
}

func (c *Tracking) prepare() error {
	if c == nil {
		return nil
	}
	if c.LogDays < 1 || c.LogDays > 90 || c.RetentionHours < 1 || c.RetentionHours > 168 {
		return invalid
	}
	for raw, target := range map[*string]*map[string]bool{&c.IgnoreLogs: &c.logNames, &c.IgnoreStats: &c.statNames} {
		if len(*raw) > 8192 {
			return invalid
		}
		names := map[string]bool{}
		for line := range strings.SplitSeq(*raw, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			n := host(line)
			if n == "" {
				return invalid
			}
			names[n] = true
		}
		*target = names
	}
	return nil
}

func ignored(names map[string]bool, name string) bool {
	for name != "" && len(names) > 0 {
		if names[name] {
			return true
		}
		_, name, _ = strings.Cut(name, ".")
	}
	return false
}

func anonymize(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return ""
	}
	addr = addr.Unmap()
	bits := 56
	if addr.Is4() {
		bits = 24
	}
	return netip.PrefixFrom(addr, bits).Masked().Addr().String()
}

func (e *Engine) telemetry(action string, data json.RawMessage) (any, error) {
	if action == "list" {
		return e.live.Load().tracking(), nil
	}
	if action == "clear" {
		// Serialize the persisted counter reset with the regular writer.
		e.statsWrite.Lock()
		defer e.statsWrite.Unlock()
		e.mu.Lock()
		defer e.mu.Unlock()
		empty := counters{DNSCounters: DNSCounters{DNSErrors: map[string]uint64{}}, Hits: map[string]uint64{}}
		raw, _ := json.Marshal(persisted{Stats: empty})
		if err := writeAtomic(e.path("totals.json"), raw); err != nil {
			return nil, err
		}
		e.stats = empty
		e.window = nil
		clear(e.clientsSeen)
		return nil, nil
	}
	if action != "save" {
		return nil, invalid
	}
	var cfg Tracking
	if json.Unmarshal(data, &cfg) != nil || cfg.prepare() != nil {
		return nil, invalid
	}
	e.tx.Lock()
	defer e.tx.Unlock()
	next := e.live.Load().clone()
	next.Tracking = &cfg
	return &cfg, e.commit(next)
}

type metricCounts struct {
	Requests uint64 `json:"requests"`
	Blocked  uint64 `json:"blocked"`
	Ads      uint64 `json:"ads"`
	Threats  uint64 `json:"threats"`
	Adult    uint64 `json:"adult"`
	Errors   uint64 `json:"errors"`
}

func (s *metricCounts) add(other metricCounts) {
	s.Requests += other.Requests
	s.Blocked += other.Blocked
	s.Ads += other.Ads
	s.Threats += other.Threats
	s.Adult += other.Adult
	s.Errors += other.Errors
}

type ranked struct {
	Name     string `json:"name"`
	Requests uint64 `json:"requests"`
	Blocked  uint64 `json:"blocked"`
	Last     int64  `json:"last"`
	ad       bool
}

type measurements struct {
	count         uint64
	sum, min, max float64
}

func (s *measurements) add(value float64) {
	if s.count == 0 || value < s.min {
		s.min = value
	}
	s.count++
	s.sum += value
	s.max = max(s.max, value)
}

func (s *measurements) merge(other measurements) {
	if other.count == 0 {
		return
	}
	if s.count == 0 || other.min < s.min {
		s.min = other.min
	}
	s.count += other.count
	s.sum += other.sum
	s.max = max(s.max, other.max)
}

func (s measurements) value() any {
	if s.count == 0 {
		return nil
	}
	return map[string]float64{"avg": s.sum / float64(s.count), "min": s.min, "max": s.max}
}

type metricBucket struct {
	metricCounts
	latency, speed   measurements
	domains, clients map[string]ranked
	incomplete       bool
}

const metricStep = 300
const maxMetricRanks = 16384

func (e *Engine) metricBucket(now int64) *metricBucket {
	if e.window == nil {
		e.window = map[int64]*metricBucket{}
	}
	key := now / metricStep
	if e.window[key] == nil {
		e.pruneMetrics(now)
		e.window[key] = &metricBucket{domains: map[string]ranked{}, clients: map[string]ranked{}}
	}
	return e.window[key]
}

func (e *Engine) pruneMetrics(now int64) {
	cfg := e.live.Load().tracking()
	for key := range e.window {
		if !cfg.Statistics || key <= now/metricStep-int64(cfg.RetentionHours)*3600/metricStep || key > now/metricStep {
			delete(e.window, key)
		}
	}
}

func (e *Engine) rankCount(bucket *metricBucket, table map[string]ranked, name string, now int64, blocked, ad bool) {
	if name == "" {
		return
	}
	row, exists := table[name]
	if !exists {
		size := 0
		for _, b := range e.window {
			size += len(b.domains) + len(b.clients)
		}
		if size >= maxMetricRanks {
			bucket.incomplete = true
			return
		}
		row.Name = name
	}
	row.Requests++
	if blocked {
		row.Blocked++
	}
	row.Last = max(row.Last, now)
	row.ad = row.ad || ad
	table[name] = row
}

func (e *Engine) recordMetric(now int64, ip, name string, d decision, failed bool, elapsed time.Duration) {
	b := e.metricBucket(now)
	b.Requests++
	ad := false
	switch {
	case failed:
		b.Errors++
	case d.block:
		b.Blocked++
		switch d.source {
		case "threat":
			b.Threats++
		case "adult":
			b.Adult++
		case "service":
		default:
			b.Ads++
			ad = true
		}
	}
	if elapsed >= 0 {
		b.latency.add(float64(elapsed) / float64(time.Millisecond))
	}
	e.rankCount(b, b.domains, name, now, d.block && !failed, ad)
	e.rankCount(b, b.clients, ip, now, d.block && !failed, false)
}

func mergeRanking(dst, src map[string]ranked) {
	for name, value := range src {
		row := dst[name]
		row.Name = name
		row.Requests += value.Requests
		row.Blocked += value.Blocked
		row.Last = max(row.Last, value.Last)
		row.ad = row.ad || value.ad
		dst[name] = row
	}
}

func rankRows(values map[string]ranked, blocked bool, limit int) []ranked {
	rows := make([]ranked, 0, len(values))
	for _, row := range values {
		if !blocked || row.Blocked > 0 {
			rows = append(rows, row)
		}
	}
	slices.SortFunc(rows, func(a, b ranked) int {
		left, right := a.Requests, b.Requests
		if blocked {
			left, right = a.Blocked, b.Blocked
		}
		if left > right {
			return -1
		}
		if left < right {
			return 1
		}
		return strings.Compare(a.Name, b.Name)
	})
	return rows[:min(limit, len(rows))]
}

func (e *Engine) Metrics(hours int) map[string]any {
	e.mu.Lock()
	defer e.mu.Unlock()
	cfg := e.live.Load().tracking()
	if hours <= 0 || hours > cfg.RetentionHours {
		hours = cfg.RetentionHours
	}
	out := map[string]any{"enabled": cfg.Statistics, "hours": hours}
	if !cfg.Statistics {
		return out
	}
	now := time.Now().Unix()
	e.pruneMetrics(now)
	first := now/metricStep - int64(hours)*3600/metricStep + 1
	series := make([]metricCounts, min(24, hours*3600/metricStep))
	var total metricCounts
	var latency, speed measurements
	domains, clients := map[string]ranked{}, map[string]ranked{}
	incomplete := false
	for key, b := range e.window {
		if key < first {
			continue
		}
		total.add(b.metricCounts)
		series[int(key-first)*len(series)/(hours*3600/metricStep)].add(b.metricCounts)
		latency.merge(b.latency)
		speed.merge(b.speed)
		mergeRanking(domains, b.domains)
		mergeRanking(clients, b.clients)
		incomplete = incomplete || b.incomplete
	}
	out["requests"], out["blocked"], out["errors"] = total.Requests, total.Blocked, total.Errors
	out["allowed"] = total.Requests - total.Blocked - total.Errors
	out["ads"], out["threats"], out["adult"] = total.Ads, total.Threats, total.Adult
	out["latency"], out["series"] = latency.value(), series
	if speed.count > 0 && e.rxCurrent != nil {
		out["download"] = map[string]float64{"current": *e.rxCurrent, "avg": speed.sum / float64(speed.count), "peak": speed.max}
	}
	if !incomplete {
		ads := 0
		for _, row := range domains {
			if row.ad {
				ads++
			}
		}
		out["domains"], out["adDomains"], out["clients"] = len(domains), ads, len(clients)
		out["topDomains"], out["topBlocked"], out["topClients"] = rankRows(domains, false, 20), rankRows(domains, true, 20), rankRows(clients, false, 128)
	}
	return out
}

// Select one default-route interface to avoid counting bridge members twice.
type rxSample struct {
	device string
	bytes  uint64
	when   time.Time
}

func readRX(now time.Time) rxSample {
	raw, err := os.ReadFile("/proc/net/route")
	if err != nil {
		return rxSample{}
	}
	device := ""
	var metric uint64
	for line := range strings.SplitSeq(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) < 8 || f[1] != "00000000" || f[7] != "00000000" || strings.Contains(f[0], "/") {
			continue
		}
		m, err := strconv.ParseUint(f[6], 10, 32)
		flags, ferr := strconv.ParseUint(f[3], 16, 32)
		if err == nil && ferr == nil && flags&1 != 0 && (device == "" || m < metric) {
			device, metric = f[0], m
		}
	}
	if device == "" {
		return rxSample{}
	}
	raw, err = os.ReadFile("/sys/class/net/" + device + "/statistics/rx_bytes")
	if err != nil {
		return rxSample{}
	}
	value, err := strconv.ParseUint(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		return rxSample{}
	}
	return rxSample{device, value, now}
}

func (e *Engine) sampleRX(previous, current rxSample) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rxCurrent = nil
	if !e.live.Load().tracking().Statistics || previous.device == "" || previous.device != current.device || current.bytes < previous.bytes || !current.when.After(previous.when) {
		return
	}
	value := float64(current.bytes-previous.bytes) / current.when.Sub(previous.when).Seconds() / 1e6
	e.rxCurrent = &value
	e.metricBucket(current.when.Unix()).speed.add(value)
}

func (e *Engine) pruneLogs(now int64, discard bool) {
	cfg := e.live.Load().tracking()
	rows := make([]entry, 0, len(e.log))
	for i := range e.log {
		row := e.log[(i+e.next)%len(e.log)]
		query := row.Category == "dns" || row.Category == "block" || row.Category == "error" && strings.HasPrefix(row.Message, "dns ")
		if query && (discard || !cfg.QueryLog || row.Time <= now-int64(cfg.LogDays)*86400 || ignored(cfg.logNames, row.Domain) || ignored(cfg.logNames, row.Alias)) {
			continue
		}
		rows = append(rows, row)
	}
	e.log, e.next = rows, 0
}
