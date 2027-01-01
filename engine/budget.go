package engine

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

const MiB = 1 << 20

var errRuleBudget = errors.New("预计重载内存超出预算，保留原规则")

// Keep headroom for the OS and other services, including in containers.
// The Go runtime limit, when configured, remains an overriding ceiling.
func detectBudget() uint64 {
	ram := uint64(1024 * MiB)
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		var kb uint64
		if _, err = fmt.Sscanf(string(data), "MemTotal: %d", &kb); err == nil && kb > 0 {
			ram = kb << 10
		}
	}
	for _, path := range []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"} {
		if data, err := os.ReadFile(path); err == nil {
			if ceiling, err := strconv.ParseUint(strings.TrimSpace(string(data)), 10, 64); err == nil && ceiling > 0 {
				ram = min(ram, ceiling)
			}
		}
	}
	return ram / 2
}

func (e *Engine) RuleMemoryBudget() uint64 {
	budget := e.ruleBudget
	if budget == 0 {
		budget = detectBudget()
	}
	if lim := debug.SetMemoryLimit(-1); lim >= 0 {
		budget = min(budget, uint64(lim))
	}
	return budget
}

func residentBytes() uint64 {
	if data, err := os.ReadFile("/proc/self/statm"); err == nil {
		var size, resident uint64
		if _, err = fmt.Sscan(string(data), &size, &resident); err == nil && resident > 0 {
			return resident * uint64(os.Getpagesize())
		}
	}
	// Darwin reports peak RSS in bytes. Linux normally takes the live
	// /proc path above, and reports peak RSS in KiB in getrusage.
	var usage unix.Rusage
	if unix.Getrusage(unix.RUSAGE_SELF, &usage) == nil && usage.Maxrss > 0 {
		if runtime.GOOS == "darwin" {
			return uint64(usage.Maxrss)
		}
		return uint64(usage.Maxrss) << 10
	}
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats.Sys - stats.HeapReleased
}

// Bound the overlap of the live snapshot, response buffers, parsed strings,
// urlfilter storage, candidate hash rows and the next merged index.
func estimateCompile(size, rows, merged int) uint64 {
	return 4*MiB + uint64(size)*3 + uint64(rows)*512 + uint64(merged)*24
}

func (e *Engine) checkBudget(size, rows int) error {
	merged := 0
	if p := e.live.Load(); p != nil && p.unified != nil {
		merged = len(p.unified.rows)
	}
	if residentBytes()+estimateCompile(size, rows, merged) > e.RuleMemoryBudget() {
		return errRuleBudget
	}
	return nil
}

const hgzBase = "https://raw.githubusercontent.com/hagezi/dns-blocklists/main/wildcard/"
const hgz = hgzBase + "light-onlydomains.txt"

type feedTier struct {
	name, url  string
	rows, size int
}

var hgzTiers = []feedTier{
	{"Pro", hgzBase + "pro-onlydomains.txt", 260000, 6 * MiB},
	{"Multi", hgzBase + "multi-onlydomains.txt", 215000, 5 * MiB},
	{"Lite", hgz, 115000, 3 * MiB},
}

func tierForURL(addr string) feedTier {
	for _, tier := range hgzTiers {
		if tier.url == addr {
			return tier
		}
	}
	return feedTier{url: addr}
}

func (e *Engine) candidates(f feed) []feedTier {
	// Only the built-in subscription is adaptive. A custom URL (including
	// an explicit link to a particular upstream list) is never rewritten.
	if f.ID != "hagezi" || f.URL != hgz {
		return []feedTier{tierForURL(f.URL)}
	}
	_, rows := e.limits()
	var conditional []feedTier
	for i, tier := range hgzTiers {
		if tier.rows <= rows && e.checkBudget(tier.size, tier.rows) == nil {
			return append(conditional, hgzTiers[i:]...)
		}
		if f.idx != nil && tier.name == f.Tier && (f.ETag != "" || f.Modified != "") && tier.rows <= rows {
			conditional = []feedTier{tier}
		}
	}
	return conditional
}
