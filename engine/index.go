// Adapted from esp32-c3-adblock src/main.cpp and tools/build_blocklist.py.
// Copyright (c) 2026 zed, MIT. See LICENSE.esp32-c3-adblock.
package engine

import (
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"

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
	rows    []item
	buckets [1025]int
	cache   [256]atomic.Uint64
}

const hashMask uint64 = (1 << 40) - 1

func (s *index) add(names []string, mask uint64) {
	s.rows = slices.Grow(s.rows, len(names))
	for _, n := range names {
		s.rows = append(s.rows, item{n, fnv40(n) | (mask << 40)})
	}
}

// Low 40 bits are the hash. The next two bits represent the allow and block lists.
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
