// Adapted from the conditional update and validated atomic replacement logic
// in esp32-c3-adblock, Copyright (c) 2026 zed, MIT. See LICENSE.esp32-c3-adblock.
package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const awa = "https://raw.githubusercontent.com/TG-Twilight/AWAvenue-Ads-Rule/main/AWAvenue-Ads-Rule.txt"

type feed struct {
	feedStatus
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	URL                    string  `json:"url"`
	Enabled                bool    `json:"enabled"`
	Count                  int     `json:"count"`
	Updated                int64   `json:"updated"`
	Status                 string  `json:"status"`
	ETag, Modified, Digest string  `json:",omitempty"`
	PreviousDigest         string  `json:",omitempty"`
	Tier                   string  `json:"tier,omitempty"`
	ViaCDN                 bool    `json:"viaCDN,omitempty"`
	PreviousTier           string  `json:",omitempty"`
	SHA256                 string  `json:"sha256,omitempty"`
	CanRollback            bool    `json:"canRollback,omitempty"`
	Duplicates             int     `json:"duplicates"`
	ValidRules             int     `json:"validRules"`
	DedupRate              float64 `json:"dedupRate"`
	match                  *dnsMatcher
	idx                    *index
	mask                   uint64
	content                [32]byte
}

func (f *feed) reset() {
	*f = feed{ID: f.ID, Name: f.Name, URL: f.URL, Enabled: f.Enabled, Status: "idle"}
}
func defaults() []feed {
	return []feed{
		{ID: "hagezi", Name: "HaGeZi · 自动分级", URL: hgz, Enabled: true, Status: "idle"},
		{ID: "awa", Name: "AWAvenue 秋风广告规则", URL: awa, Status: "idle"},
		{ID: "curated", Name: "GOODBYEADS · 专用广告域名", URL: goodDNS, Status: "idle"},
	}
}

// Catch spelling variants of the same URL without modifying saved URLs.
func feedKey(s string) string {
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".") + path + "?" + u.RawQuery
}
func validFeed(name, addr string) bool {
	if strings.TrimSpace(name) == "" || len(name) > 128 || len(addr) > 2048 || strings.ContainsAny(name+addr, "\r\n\x00") {
		return false
	}
	u, err := url.Parse(addr)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || (u.Port() != "" && u.Port() != "443") || u.Fragment != "" {
		return false
	}
	if ip, err := netip.ParseAddr(u.Hostname()); err == nil {
		return public(ip)
	}
	return true
}

var reserved = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"),
}

func public(a netip.Addr) bool {
	a = a.Unmap()
	if !a.IsGlobalUnicast() || a.IsPrivate() || a.Zone() != "" || a.Is6() && a.As16()[0]>>5 != 1 {
		return false
	}
	for _, p := range reserved {
		if p.Contains(a) {
			return false
		}
	}
	return true
}

// Resolve and pin to validated addresses on every dial, including redirects.
var fakeIP = netip.MustParsePrefix("198.18.0.0/15")

// A local DNS proxy in fake-IP mode can map GitHub to the benchmarking
// range. This exception never applies to custom URLs or a redirected host.
func allowedDial(url, h string, ip netip.Addr) bool {
	trusted := h == "raw.githubusercontent.com" && strings.HasPrefix(url, "https://raw.githubusercontent.com/") && officialFeed(url) ||
		h == "cdn.jsdelivr.net" && trustedMirror(url)
	return public(ip) || trusted && fakeIP.Contains(ip.Unmap())
}
func subscriptionDial(url string) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		h, port, err := net.SplitHostPort(addr)
		if err != nil || port != "443" {
			return nil, invalid
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", h)
		if err != nil {
			return nil, err
		}
		d := net.Dialer{Timeout: 5 * time.Second}
		var failure error = errFeedAddress
		for _, ip := range ips {
			if allowedDial(url, h, ip) {
				c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip.String(), port))
				if err == nil {
					return c, nil
				}
				failure = err
			}
		}
		return nil, failure
	}
}

type feedStatus struct {
	Reason  string `json:"reason,omitempty"`
	RetryAt int64  `json:"retryAt,omitempty"`
}

func (e *Engine) subscriptions() any {
	e.mu.Lock()
	defer e.mu.Unlock()
	list := make([]feed, 0)
	p := e.live.Load()
	for _, f := range p.Feeds {
		if state := e.progress[f.ID]; state != "" {
			f.Status = state
			if retry, ok := e.retries[f.ID]; ok && state == "failed" && f.Enabled {
				f.Reason = retry.reason
				f.RetryAt = retry.next.Unix()
			}
		}
		if !f.Enabled {
			f.Status = "disabled"
		}
		f.SHA256 = f.Digest
		f.CanRollback = f.PreviousDigest != "" && f.PreviousDigest != f.Digest
		f.Modified = ""
		f.Digest = ""
		f.PreviousDigest = ""
		f.PreviousTier = ""
		f.ETag = ""
		list = append(list, f)
	}
	return map[string]any{"items": list, "uniqueDomains": p.uniqueDomains}
}
func (p *policy) find(id string) int {
	for i, f := range p.Feeds {
		if f.ID == id {
			return i
		}
	}
	return -1
}
func (e *Engine) subscription(r request) error {
	e.tx.Lock()
	defer e.tx.Unlock()
	p := e.live.Load().clone()
	i := p.find(r.ID)
	if i < 0 && !(r.Action == "save" && r.ID == "" && len(p.Feeds) < 16) {
		return invalid
	}
	switch r.Action {
	case "update":
		if !p.Feeds[i].Enabled || !e.schedule(r.ID) {
			return invalid
		}
		return nil
	case "rollback":
		f := &p.Feeds[i]
		if !r.Confirm || f.PreviousDigest == "" || f.PreviousDigest == f.Digest {
			return invalid
		}
		active, previous := f.Digest, f.PreviousDigest
		currentTier, oldTier := f.Tier, f.PreviousTier
		// The live policy is immutable. Never publish a partial recovery or
		// reuse conditional validators belonging to the discarded generation.
		f.reset()
		f.Digest = previous
		f.Tier = oldTier
		names, err := e.readFeed(f)
		if err != nil || (len(names) == 0 && f.match == nil) {
			return errors.New("旧规则快照缺失或校验失败，已保留当前版本")
		}
		_, limit := e.limits()
		total := 0
		for _, other := range p.Feeds {
			total += other.Count
		}
		if total > 2*limit {
			return invalid
		}
		if e.cachedSnapshot(active) {
			f.PreviousDigest = active
			f.PreviousTier = currentTier
		}
		f.idx, f.mask = makeIndex(names), 1
		f.Updated = time.Now().Unix()
		p.Updated = f.Updated
	case "delete":
		p.Feeds = append(p.Feeds[:i], p.Feeds[i+1:]...)
	case "save":
		if !validFeed(r.Name, r.URL) {
			return invalid
		}
		for j, g := range p.Feeds {
			if j != i && feedKey(g.URL) == feedKey(r.URL) {
				return invalid
			}
		}
		if i < 0 {
			r.ID = token()
			i = len(p.Feeds)
			p.Feeds = append(p.Feeds, feed{ID: r.ID})
		}
		f := &p.Feeds[i]
		if f.URL != r.URL {
			// Keep the last validated snapshot active until its replacement
			// has been downloaded, validated and atomically committed.
			f.ETag = ""
			f.Modified = ""
			f.Status = "idle"
			f.Updated = 0
			f.URL = r.URL
		}
		f.Enabled = r.Enabled
		f.Name = r.Name
	default:
		return invalid
	}
	if err := e.commit(p); err != nil {
		return err
	}
	e.gcFeeds(p)
	e.mu.Lock()
	delete(e.progress, r.ID)
	delete(e.retries, r.ID)
	e.mu.Unlock()
	if r.Action == "save" && r.Enabled && (p.Feeds[i].idx == nil || p.Feeds[i].Updated == 0) {
		e.schedule(r.ID)
	}
	e.Log("subscription", r.Action+" "+r.ID)
	return nil
}
func (e *Engine) schedule(id string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.progress[id] == "updating" {
		return false
	}
	select {
	case e.updates <- id:
		e.progress[id] = "updating"
		return true
	default:
		return false
	}
}

// Failed downloads never replace the last usable snapshot. A transient
// network outage at boot gets four retries before the normal daily cycle.
type retryState struct {
	next     time.Time
	attempts int
	reason   string
}

func (s retryState) failed(now time.Time) retryState {
	delays := [...]time.Duration{time.Minute, 5 * time.Minute, 15 * time.Minute, time.Hour}
	if s.attempts >= len(delays) {
		return retryState{next: now.Add(24 * time.Hour)}
	}
	return retryState{next: now.Add(delays[s.attempts]), attempts: s.attempts + 1}
}

func (e *Engine) due() {
	now := time.Now()
	interval := int64(86400)
	if e.refreshHint.Swap(false) {
		interval = 4 * 3600
		if e.low {
			interval = 12 * 3600
		}
	}
	for _, f := range e.live.Load().Feeds {
		if !f.Enabled {
			continue
		}
		e.mu.Lock()
		retry, waiting := e.retries[f.ID]
		e.mu.Unlock()
		if waiting {
			if now.Before(retry.next) {
				continue
			}
		} else if f.idx != nil && f.Updated <= now.Unix() && now.Unix()-f.Updated < interval {
			continue
		}
		e.schedule(f.ID)
	}
}
func (e *Engine) refresh() {
	defer e.wg.Done()
	ticker := time.NewTimer(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-e.ctx.Done():
			return
		case <-ticker.C:
			e.due()
			ticker.Reset(time.Minute)
		case id := <-e.updates:
			before := e.live.Load()
			i := before.find(id)
			err := e.download(id)
			e.mu.Lock()
			current := e.live.Load()
			j := current.find(id)
			if i >= 0 && j >= 0 && current.Feeds[j].Enabled && current.Feeds[j].URL == before.Feeds[i].URL {
				if err != nil {
					e.progress[id] = "failed"
					retry := e.retries[id].failed(time.Now())
					retry.reason = feedFailure(err)
					e.retries[id] = retry
					e.logLocked("error", "subscription "+id+" update failed "+retry.reason)
				} else {
					delete(e.progress, id)
					delete(e.retries, id)
				}
			}
			e.mu.Unlock()
		}
	}
}
func (e *Engine) limits() (int, int) {
	if e.low {
		return 5 << 20, 160000
	}
	return 16 << 20, 500000
}
func (e *Engine) readFeed(f *feed) ([]string, error) {
	if f.Digest == "" {
		f.reset()
		return nil, nil
	}
	hash, err := hex.DecodeString(f.Digest)
	if err != nil || len(hash) != sha256.Size {
		return nil, invalid
	}
	file, err := os.Open(e.path("feed-" + f.Digest + ".txt"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	max, maxRows := e.limits()
	b, err := io.ReadAll(io.LimitReader(file, int64(max)+1))
	if err != nil || len(b) > max || fmt.Sprintf("%x", sha256.Sum256(b)) != f.Digest {
		return nil, invalid
	}
	if err = e.checkBudget(len(b), min(maxRows, bytes.Count(b, []byte{'\n'})+1)); err != nil {
		return nil, err
	}
	parsed, err := parseDNSList(string(b), maxRows, tierForURL(f.URL).name != "")
	if err != nil {
		return nil, err
	}
	if err = f.compile(parsed); err != nil {
		return nil, err
	}
	names := parsed.names
	f.Status = "ok"
	return names, nil
}

// Pin one previous content-addressed snapshot until the next successful
// replacement. Corrupt or missing files are never used without validation.
func (e *Engine) loadSnapshot(f *feed) ([]string, error) {
	names, err := e.readFeed(f)
	if err == nil || f.PreviousDigest == "" || f.PreviousDigest == f.Digest {
		return names, err
	}
	fallback := *f
	fallback.reset()
	fallback.Digest = f.PreviousDigest
	fallback.Tier = f.PreviousTier
	names, err = e.readFeed(&fallback)
	if err == nil {
		*f = fallback // no old conditional validators, schedule an immediate refresh
		e.Log("error", "subscription cache rolled back "+f.ID)
	}
	return names, err
}

// Do not request a 304 if the active snapshot disappeared after startup.
func (e *Engine) cachedSnapshot(digest string) bool {
	key, err := hex.DecodeString(digest)
	if err != nil || len(key) != sha256.Size {
		return false
	}
	f, err := os.Open(e.path("feed-" + digest + ".txt"))
	if err != nil {
		return false
	}
	defer f.Close()
	max, _ := e.limits()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, int64(max)+1))
	return err == nil && n <= int64(max) && hex.EncodeToString(h.Sum(nil)) == digest
}

func (e *Engine) download(id string) error {
	p := e.live.Load()
	i := p.find(id)
	if i < 0 || !p.Feeds[i].Enabled {
		return nil
	}
	f := p.Feeds[i]
	for _, tier := range e.candidates(f) {
		err := e.fetchTier(f, tier)
		if !errors.Is(err, errRuleBudget) {
			return err
		}
	}
	return errRuleBudget
}

func (e *Engine) fetchFrom(f feed, tier feedTier, addr string) error {
	// Validators only apply to the generation returned by this origin.
	if cdn := addr != tier.url; f.ViaCDN != cdn {
		f.ETag, f.Modified, f.ViaCDN = "", "", cdn
	}
	original := f.Digest
	c := &http.Client{Timeout: 45 * time.Second, Transport: &http.Transport{DialContext: subscriptionDial(addr), TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}, DisableKeepAlives: true, MaxResponseHeaderBytes: 32768}, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if officialFeed(tier.url) || trustedMirror(addr) || len(via) > 4 || !validFeed(f.Name, r.URL.String()) {
			return invalid
		}
		return nil
	}}
	req, err := http.NewRequestWithContext(e.ctx, "GET", addr, nil)
	if err != nil {
		return err
	}
	cached := f.idx != nil && e.cachedSnapshot(original)
	if cached && companion(f.URL) == "" && f.Tier == tier.name {
		if f.ETag != "" {
			req.Header.Set("If-None-Match", f.ETag)
		}
		if f.Modified != "" {
			req.Header.Set("If-Modified-Since", f.Modified)
		}
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return e.acceptResponse(f, tier, c, resp, cached)
}

func (e *Engine) acceptResponse(f feed, tier feedTier, c *http.Client, resp *http.Response, cached bool) error {
	original := f.Digest
	var normalized []byte
	if resp.StatusCode == http.StatusOK {
		max, maxRows := e.limits()
		raw, err := io.ReadAll(io.LimitReader(resp.Body, int64(max)+1))
		if err != nil {
			return err
		}
		if len(raw) > max {
			return invalid
		}
		if err = e.checkBudget(len(raw), min(maxRows, bytes.Count(raw, []byte{'\n'})+1)); err != nil {
			return err
		}
		var parsed *parsedList
		if companion(f.URL) != "" {
			parsed, err = pairedDomains(e.ctx, c, f.URL, raw, max, maxRows)
			if err != nil {
				return err
			}

		} else {
			parsed, err = parseDNSList(string(raw), maxRows, tier.name != "")
			if err != nil {
				return err
			}
		}
		names := parsed.names
		if (f.Tier == tier.name && len(names)*2 < f.Count) || f.URL == awa && len(names) < 100 || tier.name != "" && len(names) < tier.rows/2 {
			return invalid
		}
		f.Tier = tier.name
		normalized = []byte(parsed.canonical())
		if len(normalized) > max {
			return invalid
		}
		fingerprint := sha256.Sum256(normalized)
		f.Digest = hex.EncodeToString(fingerprint[:])
		f.ETag = resp.Header.Get("ETag")
		f.Modified = resp.Header.Get("Last-Modified")
		if f.idx == nil || f.Digest != original {
			if err = e.checkBudget(len(normalized), len(names)+len(parsed.allow)); err != nil {
				return err
			}
			f.ValidRules = 0
			if err := f.compile(parsed); err != nil {
				return err
			}
			f.idx = makeIndex(names)
			f.mask = 1
		}
		f.metrics(parsed)
	} else if resp.StatusCode != http.StatusNotModified {
		return feedHTTPError(resp.StatusCode)
	} else if f.Tier != tier.name || companion(f.URL) != "" || !cached || (f.ETag == "" && f.Modified == "") {
		return invalid
	}
	f.Status = "ok"
	f.Updated = time.Now().Unix()
	return e.publishSnapshot(f, original, cached, normalized)
}

func (e *Engine) publishSnapshot(f feed, original string, cached bool, normalized []byte) error {
	id := f.ID
	e.tx.Lock()
	defer e.tx.Unlock()
	p := e.live.Load().clone()
	i := p.find(id)
	if i < 0 || p.Feeds[i].URL != f.URL || p.Feeds[i].Digest != original || !p.Feeds[i].Enabled {
		return nil
	}
	_, maxRows := e.limits()
	n := f.Count
	for j, other := range p.Feeds {
		if j != i {
			n += other.Count
		}
	}
	if n > maxRows*2 {
		return invalid
	}
	if normalized != nil && (!cached || original != f.Digest) {
		if cached && original != f.Digest {
			f.PreviousDigest = original
			f.PreviousTier = p.Feeds[i].Tier
		}
		if err := writeAtomic(e.path("feed-"+f.Digest+".txt"), normalized); err != nil {
			return err
		}
	}
	if f.content == p.Feeds[i].content && p.Feeds[i].idx != nil {
		f.idx, f.mask = p.Feeds[i].idx, p.Feeds[i].mask
	}
	f.Name = p.Feeds[i].Name
	p.Feeds[i] = f
	p.Updated = f.Updated
	if err := e.commit(p); err != nil {
		e.gcFeeds(e.live.Load())
		return err
	}
	e.gcFeeds(p)
	e.Log("subscription", fmt.Sprintf("%s %d", id, f.Count))
	return nil
}
func (e *Engine) gcFeeds(p *policy) {
	entries, _ := os.ReadDir(e.dir)
	for _, entry := range entries {
		name := entry.Name()
		if len(name) != 73 || !strings.HasPrefix(name, "feed-") || !strings.HasSuffix(name, ".txt") {
			continue
		}
		key := name[5:69]
		if _, err := hex.DecodeString(key); err != nil {
			continue
		}
		keep := false
		for _, f := range p.Feeds {
			if f.Digest == key || f.PreviousDigest == key {
				keep = true
			}
		}
		if !keep {
			_ = os.Remove(filepath.Join(e.dir, name))
		}
	}
}

// Index the union once at source changes. A feed retains a bit in the
// shared immutable index, so toggling it only changes the active mask.
// The independent files remain the source of truth for restore/rollback.
func (p *policy) reindex() {
	var total, retained int
	previous := p.enabled
	p.enabled = 0
	p.scopedFeeds = 0

	changed := false
	for i, f := range p.Feeds {
		if f.idx == nil {
			continue
		}
		bit := uint64(1) << i
		total += f.Count
		if f.idx != p.unified || f.mask != bit {
			changed = true
		}
		if f.idx == p.unified {
			retained++
		}
		if !f.Enabled {
			continue
		}
		p.enabled |= bit
		if f.match != nil {
			p.scopedFeeds |= bit
		}
		for j := 0; j < i; j++ {
			g := p.Feeds[j]
			if g.Enabled && g.idx != nil && g.content == f.content {
				// Mirrors with identical normalized domains are one vote.
				p.enabled &^= bit
				break
			}
		}
	}
	if !changed && p.unified != nil && retained == p.unified.feeds {
		if previous != p.enabled || p.enabled == 0 {
			p.refreshMembership()
		}
		return
	}
	merged := &index{rows: make([]item, 0, total)}
	for i, f := range p.Feeds {
		if f.idx == nil {
			continue
		}
		for _, v := range f.idx.rows {
			if f.mask != 0 && (v.hash>>40)&f.mask == 0 {
				continue
			}
			merged.rows = append(merged.rows, item{v.name, v.hash&hashMask | 1<<(40+i)})
		}
		merged.feeds++
		p.Feeds[i].idx = merged
		p.Feeds[i].mask = 1 << i
	}
	merged.finish()
	p.unified = merged
	p.refreshMembership()
}
func (p *policy) refreshMembership() {
	// Keep manual and administrator-disabled records. Revoke active
	// learned entries after their last corroborating evidence disappears.
	// A missing cache on restore is inconclusive until refresh succeeds.
	complete := true
	for _, f := range p.Feeds {
		if f.Enabled && f.idx == nil {
			complete = false
			break
		}
	}
	if complete {
		for name, r := range p.Black {
			if r.Enabled && r.Source == "subscription" {
				evidence := p.unified.lookup(name, fnv40(name))
				if !p.trustedEvidence(name, evidence) {
					delete(p.Black, name)
				}
			}
		}
	}
	p.uniqueDomains = 0
	if p.local != nil {
		for _, v := range p.local.rows {
			if v.hash>>40&localBlock != 0 && p.unified.lookup(v.name, v.hash&hashMask)&p.enabled == 0 {
				p.uniqueDomains++
			}
		}
	}
	for _, v := range p.unified.rows {
		if (v.hash>>40)&p.enabled != 0 {
			p.uniqueDomains++
		}
	}
}

// RefreshFeeds only enqueues enabled subscriptions. In-flight refreshes
// already own their queue slot, and downloaded snapshots keep their validators.
func (e *Engine) RefreshFeeds() int {
	count := 0
	for _, f := range e.live.Load().Feeds {
		if f.Enabled && e.schedule(f.ID) {
			count++
		}
	}
	return count
}
