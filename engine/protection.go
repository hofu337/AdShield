package engine

import (
	"encoding/json"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/miekg/dns"
)

type Rewrite struct {
	Domain string `json:"domain"`
	Answer string `json:"answer"`
}
type Protection struct {
	Enabled      bool      `json:"enabled"`
	SafeBrowsing bool      `json:"safeBrowsing"`
	Parental     bool      `json:"parental"`
	SafeSearch   bool      `json:"safeSearch"`
	Custom       string    `json:"custom"`
	Rewrites     []Rewrite `json:"rewrites"`
	Services     []string  `json:"services"`
	custom       *parsedList
	index        *index
}

var serviceCatalog = map[string][]string{
	"youtube":   {"youtube.com", "youtu.be", "googlevideo.com", "ytimg.com"},
	"tiktok":    {"tiktok.com", "tiktokcdn.com", "tiktokv.com"},
	"facebook":  {"facebook.com", "fbcdn.net", "messenger.com"},
	"instagram": {"instagram.com", "cdninstagram.com"},
	"x":         {"x.com", "twitter.com", "twimg.com", "t.co"},
	"discord":   {"discord.com", "discord.gg", "discordapp.com"},
	"reddit":    {"reddit.com", "redd.it", "redditmedia.com"},
	"netflix":   {"netflix.com", "nflxvideo.net", "nflximg.net"},
	"steam":     {"steampowered.com", "steamcommunity.com", "steamstatic.com"},
	"bilibili":  {"bilibili.com", "bilivideo.com", "hdslb.com"},
}

func (p *policy) protection() *Protection {
	if p.Protection == nil {
		return &Protection{Enabled: true, Rewrites: []Rewrite{}, Services: []string{}}
	}
	return p.Protection
}
func (c *Protection) prepare() error {
	if c == nil {
		return nil
	}
	if len(c.Custom) > 128*1024 || len(c.Rewrites) > 256 || len(c.Services) > len(serviceCatalog) {
		return invalid
	}
	c.custom, c.index = nil, nil
	if strings.TrimSpace(c.Custom) != "" {
		rules, err := parseDNSList(c.Custom, 5000, false)
		if err != nil {
			return err
		}
		c.custom, c.index = rules, makeIndex(rules.names)
	}
	seen := map[string]bool{}
	for i, r := range c.Rewrites {
		n := host(r.Domain)
		addr, err := netip.ParseAddr(r.Answer)
		if n == "" || seen[n] || err == nil && (addr.IsMulticast() || addr.Zone() != "") || err != nil && host(r.Answer) == "" {
			return invalid
		}
		c.Rewrites[i].Domain = n
		seen[n] = true
	}
	for _, id := range c.Services {
		if _, ok := serviceCatalog[id]; !ok {
			return invalid
		}
	}
	return nil
}
func matchesSuffix(name, domain string) bool {
	return name == domain || strings.HasSuffix(name, "."+domain)
}
func (p *policy) customDecision(name string, allow bool) *decision {
	c := p.protection()
	if c.custom == nil {
		return nil
	}
	if allow {
		for _, n := range c.custom.allow {
			if matchesSuffix(name, n) {
				return &decision{hit: "custom allow", source: "custom"}
			}
		}
		return nil
	}
	for suffix := name; strings.Contains(suffix, "."); {
		if c.index.has(suffix, fnv40(suffix)) && (suffix == name || c.custom.subtree[suffix]) {
			return &decision{block: true, hit: "custom block", source: "custom"}
		}
		_, suffix, _ = strings.Cut(suffix, ".")
	}
	for _, id := range c.Services {
		for _, n := range serviceCatalog[id] {
			if matchesSuffix(name, n) {
				return &decision{block: true, hit: "service " + id, source: "service"}
			}
		}
	}
	return nil
}
func (p *policy) rewrite(q *dns.Msg, d decision) *dns.Msg {
	c := p.protection()
	if !c.Enabled || d.hit != "" || d.protected || d.block {
		return nil
	}
	name := host(q.Question[0].Name)
	target := ""
	for _, r := range c.Rewrites {
		if r.Domain == name {
			target = r.Answer
			break
		}
	}
	if target == "" && c.SafeSearch {
		switch name {
		case "www.google.com", "google.com":
			target = "forcesafesearch.google.com"
		case "www.bing.com", "bing.com":
			target = "strict.bing.com"
		case "www.youtube.com", "youtube.com", "m.youtube.com":
			target = "restrict.youtube.com"
		case "duckduckgo.com":
			target = "safe.duckduckgo.com"
		}
	}
	if target == "" {
		return nil
	}
	m := new(dns.Msg).SetReply(q)
	m.RecursionAvailable = true
	h := dns.RR_Header{Name: q.Question[0].Name, Class: dns.ClassINET, Ttl: 60}
	if addr, err := netip.ParseAddr(target); err == nil {
		if addr.Is4() && q.Question[0].Qtype == dns.TypeA {
			h.Rrtype = dns.TypeA
			m.Answer = []dns.RR{&dns.A{Hdr: h, A: net.IP(addr.AsSlice())}}
		} else if addr.Is6() && q.Question[0].Qtype == dns.TypeAAAA {
			h.Rrtype = dns.TypeAAAA
			m.Answer = []dns.RR{&dns.AAAA{Hdr: h, AAAA: net.IP(addr.AsSlice())}}
		}
	} else {
		h.Rrtype = dns.TypeCNAME
		m.Answer = []dns.RR{&dns.CNAME{Hdr: h, Target: dns.Fqdn(target)}}
	}
	return m
}
func (e *Engine) protectionAction(data json.RawMessage) (any, error) {
	var req struct {
		Action, Domain string
		Protection
	}
	if json.Unmarshal(data, &req) != nil {
		return nil, invalid
	}
	switch req.Action {
	case "list":
		return map[string]any{"config": e.live.Load().protection(), "catalog": serviceCatalog}, nil
	case "check":
		name := host(req.Domain)
		if name == "" {
			return nil, invalid
		}
		d := e.live.Load().decide(name, time.Now().Unix())
		return map[string]any{"domain": name, "blocked": d.block, "source": d.source, "exception": d.hit != "" && !d.block || d.protected}, nil
	case "save":
		e.tx.Lock()
		defer e.tx.Unlock()
		// Partial updates preserve all fields which are absent from a request.
		current := *e.live.Load().protection()
		current.Rewrites = slices.Clone(current.Rewrites)
		current.Services = slices.Clone(current.Services)
		if json.Unmarshal(data, &current) != nil || current.prepare() != nil {
			return nil, invalid
		}
		next := e.live.Load().clone()
		next.Protection = &current
		for _, category := range []struct {
			id, file string
			enabled  bool
		}{
			{"threat", "tif.mini-onlydomains.txt", current.SafeBrowsing},
			{"adult", "nsfw-onlydomains.txt", current.Parental},
		} {
			i := next.find(category.id)
			if i < 0 && category.enabled {
				if len(next.Feeds) >= 16 {
					return nil, invalid
				}
				next.Feeds = append(next.Feeds, feed{ID: category.id, Name: "HaGeZi · " + category.id, URL: hgzCDN + category.file, Enabled: true, Status: "idle"})
			} else if i >= 0 {
				next.Feeds[i].Enabled = category.enabled
			}
		}
		if err := e.commit(next); err != nil {
			return nil, err
		}
		e.due()
		return map[string]any{"config": &current, "catalog": serviceCatalog}, nil
	}
	return nil, invalid
}

// Category attribution uses the same full-key and scoped matcher validation
// as ordinary blocking. A shared domain in an advertising list is insufficient.
func (p *policy) category(name string) string {
	for _, category := range []string{"threat", "adult"} {
		i := p.find(category)
		if i < 0 {
			continue
		}
		f := p.Feeds[i]
		if !f.Enabled || f.idx == nil {
			continue
		}
		for suffix := name; strings.Contains(suffix, "."); {
			if f.idx.lookup(suffix, fnv40(suffix))&f.mask != 0 {
				if f.match != nil && f.match.suffixes && f.match.verify(name, false) || suffix == name && (f.match == nil || !f.match.suffixes) {
					return category
				}
			}
			_, suffix, _ = strings.Cut(suffix, ".")
		}
	}
	return ""
}
