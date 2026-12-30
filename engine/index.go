// Adapted from esp32-c3-adblock src/main.cpp and tools/build_blocklist.py.
// Copyright (c) 2026 zed, MIT. See LICENSE.esp32-c3-adblock.
package engine

import (
	"errors"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"unicode"

	"golang.org/x/net/publicsuffix"
)

// fnv40 deliberately keeps the original on-device hash function. A hash match
// alone never makes a decision: collision buckets retain and verify full keys.
func fnv40(name string) uint64 {
	h := uint64(0xcbf29ce484222325)
	for i := 0; i < len(name); i++ {
		h = (h ^ uint64(name[i])) * 0x100000001b3
	}
	return h & ((1 << 40) - 1)
}

type item struct {
	name string
	hash uint64
}
type index struct {
	feeds   int
	rows    []item
	buckets [1025]int
	cache   [256]atomic.Uint64
}

const hashMask uint64 = (1 << 40) - 1

// After removing the 40 hash bits, 16 bits identify sources and one
// records the label check. No suffix parsing on the DNS query path.
const adEvidence uint64 = 1 << 16

func (s *index) add(names []string, mask uint64) {
	s.rows = slices.Grow(s.rows, len(names))
	for _, n := range names {
		s.rows = append(s.rows, item{n, fnv40(n) | (mask << 40)})
	}
	s.feeds++
}

func makeIndex(names []string) *index {
	s := new(index)
	s.add(names, 1)
	s.finish()
	return s
}

// Low 40 bits retain the original FNV key. Bits 40..55 encode the exact
// contributing subscriptions without increasing the size of an index row.
func (s *index) finish() {
	slices.SortFunc(s.rows, func(a, b item) int {
		if x, y := a.hash&hashMask, b.hash&hashMask; x != y {
			if x < y {
				return -1
			}
			return 1
		}
		return strings.Compare(a.name, b.name)
	})
	used := 0
	for _, v := range s.rows {
		if used > 0 && s.rows[used-1].name == v.name {
			s.rows[used-1].hash |= v.hash
			continue
		}
		if adLabel(v.name) || dedicatedAdHost(v.name) {
			v.hash |= adEvidence << 40
		}
		s.rows[used] = v
		used++
		s.buckets[((v.hash&hashMask)>>30)+1]++
	}
	clear(s.rows[used:])
	s.rows = s.rows[:used]
	for i := 1; i < len(s.buckets); i++ {
		s.buckets[i] += s.buckets[i-1]
	}
}

func (s *index) has(n string, h uint64) bool { return s.lookup(n, h) != 0 }
func (s *index) lookup(n string, h uint64) uint64 {
	if s == nil {
		return 0
	}
	slot := &s.cache[h&255]
	// A negative entry is permitted only for a hash absent altogether.
	// Positive entries cache an offset and still compare the full key.
	const absent uint64 = 1 << 40
	if hit := slot.Load(); hit == absent|h {
		return 0
	} else if hit != 0 && hit < absent && s.rows[hit-1].name == n {
		return s.rows[hit-1].hash >> 40
	}
	b := h >> 30
	lo, hi := s.buckets[b], s.buckets[b+1]
	for lo < hi {
		mid := (lo + hi) / 2
		if s.rows[mid].hash&hashMask < h {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if lo == len(s.rows) || s.rows[lo].hash&hashMask != h {
		slot.Store(absent | h)
		return 0
	}
	for i := lo; i < len(s.rows) && s.rows[i].hash&hashMask == h; i++ {
		if s.rows[i].name == n {
			slot.Store(uint64(i + 1))
			return s.rows[i].hash >> 40
		}
	}
	return 0
}

// Accept plain ASCII DNS hostnames and explicit punycode. Preserve the www
// label and reject public suffixes, address literals and single-label names.
func host(n string) string {
	n = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(n), "."))
	if len(n) < 3 || len(n) > 253 || !strings.Contains(n, ".") {
		return ""
	}
	if n[0] >= '0' && n[0] <= '9' {
		if _, err := netip.ParseAddr(n); err == nil {
			return ""
		}
	}
	for part := range strings.SplitSeq(n, ".") {
		if len(part) == 0 || len(part) > 63 || part[0] == '-' || part[len(part)-1] == '-' {
			return ""
		}
		for _, c := range part {
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return ""
			}
		}
	}
	if suffix, _ := publicsuffix.PublicSuffix(n); suffix == n {
		return ""
	}
	return n
}

// The subscription grammar is intentionally narrow. Unsupported cosmetic and
// path-specific rules must never be truncated into broader host blocks.
func parseList(body string, limit int) ([]string, error) {
	parsed, err := parseDNSList(body, limit, false)
	if err != nil {
		return nil, err
	}
	return parsed.names, nil
}

type parsedList struct {
	names, allow      []string
	subtree           map[string]bool
	valid, duplicates int
}

func parseDNSList(body string, limit int, wildcard bool) (*parsedList, error) {
	parsed := new(parsedList)
	// Most feeds are already one name per line. Bound the initial map by
	// both the input size and the row budget, including for all-comment feeds.
	denied := make(map[string]bool, max(0, min(limit, len(body)/24, 100000)))
	except := map[string]struct{}{}
	for raw := range strings.SplitSeq(strings.TrimPrefix(body, "\ufeff"), "\n") {
		if len(raw) >= 64<<10 {
			return nil, errors.New("subscription line too long")
		}
		line := strings.TrimSpace(raw)
		if line == "" || strings.ContainsAny(line[:1], "#;!/[") {
			continue
		}
		if strings.HasPrefix(line, "<") {
			return nil, errors.New("invalid subscription content")
		}
		// dnsmasq address rules are accepted only with an explicit
		// sinkhole target. Never convert upstream routes to blocks.
		if rest, ok := strings.CutPrefix(line, "address=/"); ok {
			domain, value, ok := strings.Cut(rest, "/")
			if !ok || (value != "0.0.0.0" && value != "::" && value != "#") {
				continue
			}
			line = host(domain)
			if line == "" {
				continue
			}
		}
		if strings.ContainsAny(line, "$*/?@") && !strings.HasPrefix(line, "@@||") {
			continue
		}
		if strings.Contains(line, "##") || strings.Contains(line, "#@#") || strings.Contains(line, "#?#") || strings.Contains(line, "#%#") {
			continue
		}
		if i := strings.IndexByte(line, '#'); i >= 0 {
			if line[i-1] != ' ' && line[i-1] != '\t' {
				continue
			}
			line = strings.TrimSpace(line[:i])
		}
		allow := strings.HasPrefix(line, "@@||")
		if allow {
			line = line[2:]
		}
		suffix := strings.HasPrefix(line, "||")
		if suffix {
			line = strings.TrimSuffix(line[2:], "^")
		}
		if i := strings.IndexFunc(line, unicode.IsSpace); i >= 0 {
			switch line[:i] {
			case "0.0.0.0", "127.0.0.1", "::1", "::":
				line = line[i:]
			default:
				continue
			}
		}
		for d := range strings.FieldsSeq(line) {
			name := host(d)
			if name == "" {
				continue
			}
			parsed.valid++
			if allow {
				if _, exists := except[name]; exists {
					parsed.duplicates++
				}
				except[name] = struct{}{}
			} else {
				scope, exists := denied[name]
				if exists {
					parsed.duplicates++
				}
				denied[name] = scope || suffix || wildcard
			}
			if len(denied)+len(except) > limit {
				return nil, errors.New("subscription too large")
			}
		}
	}
	for name := range except {
		delete(denied, name)
		parsed.allow = append(parsed.allow, strings.Clone(name))
	}
	slices.Sort(parsed.allow)
	if len(denied) == 0 && len(except) == 0 {
		return nil, errors.New("no usable DNS rule")
	}
	names := make([]string, 0, len(denied))
	// Pack small strings into bounded pages. A retained name must not
	// keep an entire HTTP response or a discarded feed generation alive.
	var page strings.Builder
	for n := range denied {
		if page.Cap()-page.Len() < len(n) {
			page.Reset()
			page.Grow(4096)
		}
		start := page.Len()
		page.WriteString(n)
		names = append(names, page.String()[start:])
	}
	slices.Sort(names)
	parsed.names, parsed.subtree = names, denied
	return parsed, nil
}
