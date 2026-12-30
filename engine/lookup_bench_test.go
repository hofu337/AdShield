package engine

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkTwoFeeds(b *testing.B) {
	base := os.Getenv("ADSHIELD_LIST_DIR")
	if base == "" {
		b.Skip("requires saved feed snapshots")
	}
	p := newPolicy()
	for i, name := range []string{"awa.txt", "hgz.txt"} {
		raw, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			b.Fatal(err)
		}
		names, err := parseList(string(raw), 160000)
		if err != nil {
			b.Fatal(err)
		}
		p.Feeds[i].Enabled = true
		p.Feeds[i].idx = makeIndex(names)
		p.Feeds[i].Count = len(names)
		p.Feeds[i].content = sha256.Sum256([]byte(strings.Join(names, "\n")))
	}
	p.reindex()
	for _, tc := range []struct {
		label, domain string
		blocked       bool
	}{
		{"miss", "news.example.org", false},
		{"both", "adreq.vivo.com.cn", true},
		{"cn", "ad4.sina.com.cn", true},
		{"international", "adserver1.backbeatmedia.com", true},
		{"ordinaryHit", "telemetry.001-studio.com", true},
	} {
		b.Run(tc.label, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if p.decide(tc.domain, 1).block != tc.blocked {
					b.Fatal(tc.domain)
				}
			}
		})
	}
}
