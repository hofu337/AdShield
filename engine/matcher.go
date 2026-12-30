package engine

import (
	"crypto/sha256"
	_ "embed"
	"math/bits"
	"strings"

	"github.com/AdguardTeam/urlfilter"
	"github.com/AdguardTeam/urlfilter/filterlist"
)

// Never pass untrusted browser syntax to the DNS engine. The canonical grammar
// preserves host equality, subtree scope and @@ across restart and rollback.
func (p *parsedList) canonical() string {
	var b strings.Builder
	for _, name := range p.names {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		if p.subtree[name] {
			b.WriteString("||")
			b.WriteString(name)
			b.WriteByte('^')
		} else {
			b.WriteString(name)
		}
	}
	for _, name := range p.allow {
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("@@||")
		b.WriteString(name)
		b.WriteByte('^')
	}
	return b.String()
}

type dnsMatcher struct {
	resolver     *urlfilter.DNSEngine
	allow, exact *index
	suffixes     bool
}

func (f *feed) metrics(p *parsedList) {
	f.ValidRules, f.Duplicates = p.valid, p.duplicates
	f.DedupRate = float64(p.duplicates) / float64(max(1, p.valid))
}

func (f *feed) compile(p *parsedList) error {
	// Mirrors count as a single vote for automatic learning even if they
	// differ in syntax. Scope and exceptions are still evaluated per source.
	h := sha256.New()
	var row [254]byte
	var rules strings.Builder
	suffixes := 0
	for i, n := range p.names {
		k := copy(row[:], n)
		if i < len(p.names)-1 {
			row[k] = '\n'
			k++
		}
		h.Write(row[:k])
		if p.subtree[n] {
			rules.WriteString("||")
			rules.WriteString(n)
			rules.WriteString("^\n")
			suffixes++
		}
	}
	h.Sum(f.content[:0])
	f.Count = len(p.names)
	if f.ValidRules == 0 {
		f.metrics(p)
	}
	f.match = nil
	if suffixes == 0 && len(p.allow) == 0 {
		return nil
	}
	for _, n := range p.allow {
		rules.WriteString("@@||")
		rules.WriteString(n)
		rules.WriteString("^\n")
	}
	storage, err := filterlist.NewRuleStorage([]filterlist.Interface{
		filterlist.NewString(&filterlist.StringConfig{RulesText: rules.String(), ID: 1, IgnoreCosmetic: true}),
	})
	if err != nil {
		return err
	}
	matcher := &dnsMatcher{resolver: urlfilter.NewDNSEngine(storage), suffixes: suffixes > 0}
	if matcher.resolver.RulesCount() != uint64(suffixes+len(p.allow)) {
		return invalid
	}
	if len(p.allow) > 0 {
		matcher.allow = makeIndex(p.allow)
	}
	if suffixes > 0 && suffixes < len(p.names) {
		names := make([]string, 0, len(p.names)-suffixes)
		for _, n := range p.names {
			if !p.subtree[n] {
				names = append(names, n)
			}
		}
		matcher.exact = makeIndex(names)
	}
	f.match = matcher
	return nil
}

func (m *dnsMatcher) verify(n string, exception bool) bool {
	var result urlfilter.DNSResult
	ok := m.resolver.MatchRequestInto(&urlfilter.DNSRequest{Hostname: n}, &result)
	return ok && result.NetworkRule != nil && result.NetworkRule.Whitelist == exception
}

// Walk DNS label boundaries through the sorted 40-bit index. Every hash hit
// already has a full key comparison. urlfilter verifies scoped candidates on
// the original name. All enabled exceptions participate before any block.
func (p *policy) exception(n string) string {
	for mask := p.scopedFeeds; mask != 0; mask &= mask - 1 {
		f := &p.Feeds[bits.TrailingZeros64(mask)]
		if f.match.allow == nil {
			continue
		}
		for key := n; strings.Contains(key, "."); {
			if f.match.allow.has(key, fnv40(key)) && f.match.verify(n, true) {
				return f.ID
			}
			_, key, _ = strings.Cut(key, ".")
		}
	}
	return ""
}

func (p *policy) membership(n string) (evidence uint64, source string, inherited bool) {
	exact := p.unified.lookup(n, fnv40(n))
	if mask := exact & p.enabled; mask != 0 {
		i := bits.TrailingZeros64(mask)
		f := &p.Feeds[i]
		if f.match == nil || !f.match.suffixes || f.match.verify(n, false) {
			return exact, f.ID, false
		}
		// A mixed file can have both exact hosts and subtree rules.
		if f.match.exact != nil && f.match.exact.has(n, fnv40(n)) {
			return exact, f.ID, false
		}
	}
	if p.scopedFeeds == 0 {
		return 0, "", false
	}
	for key := n; ; {
		_, key, _ = strings.Cut(key, ".")
		if !strings.Contains(key, ".") {
			break
		}
		found := p.unified.lookup(key, fnv40(key))
		for mask := found & p.scopedFeeds; mask != 0; mask &= mask - 1 {
			i := bits.TrailingZeros64(mask)
			f := &p.Feeds[i]
			if f.match.suffixes && f.match.verify(n, false) {
				// Inherited decisions do not promote the descendant to
				// a persistent automatic rule for a shared hosting zone.
				return uint64(1) << i, f.ID, true
			}
		}
	}
	return 0, "", false
}

// Exact first-party exceptions are reviewed separately from subscriptions.
// A compromised subdomain cannot inherit the exemption.
//
//go:embed exceptions.txt
var exceptionText string

var protected = func() map[string]bool {
	out := make(map[string]bool)
	for _, name := range strings.Fields(exceptionText) {
		if name == host(name) {
			out[name] = true
		}
	}
	return out
}()
