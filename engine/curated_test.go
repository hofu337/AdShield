package engine

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPairedDomains(t *testing.T) {
	raw := "||ads.example.com^$important\n||ads.example.com^\n||ad4.example.org^\n||ads.important.org^\n@@||ads.important.org^\n||ad.login.example.net^\n||ad*.test^\n||ads.news.net^$image\n||news.example.com^"
	for _, v := range []string{"", "<html>", "||allow.example.org^"} {
		if _, err := dedicatedDomains(raw, v, 100, 1, 1); err == nil {
			t.Fatal("invalid exception file")
		}
	}
	names, err := dedicatedDomains(raw, "@@||example.org^$important", 100, 1, 1)
	if err != nil || !slices.Equal(names, []string{"ads.example.com"}) {
		t.Fatal(names, err)
	}
	if companion(goodDNS+"?extra") != "" || companion(shiyiDNS) == "" {
		t.Fatal("URL matching")
	}
}
func TestPairedSourceFiles(t *testing.T) {
	dir := os.Getenv("ADSHIELD_PAIRED_DIR")
	if dir == "" {
		t.Skip("optional local source fixtures")
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name+".txt"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, pair := range [][2]string{{"dns", "allow"}, {"shiyi-block", "shiyi-allow"}} {
		minimum := 5
		if pair[0] == "dns" {
			minimum = 500
		}
		names, err := dedicatedDomains(read(pair[0]), read(pair[1]), 160000, minimum, 50)
		if err != nil {
			t.Fatal(pair, err)
		}
		t.Log(pair[0], len(names))
	}
}
