package engine

// Paired source configuration adapted from Adguard-Home-For-Magisk-Mod,
// Copyright (c) 2025 liuzq2002, MIT. See licenses/Adguard-Home-For-Magisk-Mod.txt.
// Only canonical upstream HTTPS addresses are used. Lists are not bundled.
import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
)

const goodBase = "https://raw.githubusercontent.com/8680/GOODBYEADS/master/data/rules/"
const goodDNS = goodBase + "dns.txt"
const shiyiBase = "https://raw.githubusercontent.com/liuzq2002/shiyi/main/shiyi-"
const shiyiDNS = shiyiBase + "block.txt"

func companion(raw string) string {
	switch raw {
	case goodDNS:
		return goodBase + "allow.txt"
	case shiyiDNS:
		return shiyiBase + "allow.txt"
	}
	return ""
}
func officialFeed(raw string) bool { return raw == awa || raw == hgz || companion(raw) != "" }

// Treat both downloads as one generation. Never interpret mixed browser
// filters, regular expressions, resources or modifiers as whole DNS zones.
func pairedDomains(ctx context.Context, c *http.Client, url string, body []byte, limit, rows int) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", companion(url), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, invalid
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil || len(raw) > limit {
		return nil, invalid
	}
	minimum := 5
	if url == goodDNS {
		minimum = 500
	}
	return dedicatedDomains(string(body), string(raw), rows, minimum, 50)
}
func dedicatedDomains(body, exceptions string, rows, minimum, minExceptions int) ([]string, error) {
	allow, deny := map[string]bool{}, map[string]bool{}
	for i, raw := range []string{exceptions, body} {
		for line := range strings.SplitSeq(raw, "\n") {
			line = strings.TrimSpace(line)
			if len(line) > 65535 || strings.HasPrefix(line, "<") {
				return nil, invalid
			}
			rule, except := strings.CutPrefix(line, "@@")
			if i == 0 && !except {
				continue
			}
			rule, ok := strings.CutPrefix(rule, "||")
			if !ok {
				continue
			}
			rule, ok = strings.CutSuffix(strings.TrimSuffix(rule, "$important"), "^")
			if !ok {
				continue
			}
			if !except && !strings.HasPrefix(rule, "ad") && !strings.HasPrefix(rule, "guanggao") {
				continue
			}
			n := host(rule)
			if n == "" {
				continue
			}
			if except {
				allow[n] = true
			} else if (adLabel(n) || dedicatedAdHost(n)) && !protected[n] && !sensitive(n) {
				deny[n] = true
			}
			if len(allow)+len(deny) > rows {
				return nil, invalid
			}
		}
		if i == 0 && len(allow) < minExceptions {
			return nil, invalid
		}
	}
	names := make([]string, 0, len(deny))
next:
	for n := range deny {
		for suffix := n; suffix != ""; {
			if allow[suffix] {
				continue next
			}
			_, suffix, _ = strings.Cut(suffix, ".")
		}
		names = append(names, n)
	}
	if len(names) < minimum {
		return nil, invalid
	}
	slices.Sort(names)
	return names, nil
}
