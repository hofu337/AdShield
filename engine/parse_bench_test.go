package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkParseSubscription(b *testing.B) {
	base := os.Getenv("ADSHIELD_LIST_DIR")
	if base == "" {
		b.Skip("requires pinned feed snapshots")
	}
	for _, file := range []string{"awa.txt", "hgz.txt"} {
		raw, err := os.ReadFile(filepath.Join(base, file))
		if err != nil {
			b.Fatal(err)
		}
		body := string(raw)
		b.Run(file, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				names, err := parseList(body, 160000)
				if err != nil || len(names) == 0 {
					b.Fatal("invalid fixture", err)
				}
			}
		})
	}
}
