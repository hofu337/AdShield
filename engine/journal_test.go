package engine

import (
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestJournalRotateAndPrune(t *testing.T) {
	j := &journal{dir: t.TempDir(), limit: 1}
	now := time.Now()
	for _, msg := range []string{"first", "second"} {
		if err := j.write(entry{Category: "audit", Message: msg}, now); err != nil {
			t.Fatal(err)
		}
	}
	archives, _ := filepath.Glob(filepath.Join(j.dir, "*.gz"))
	if len(archives) != 1 {
		t.Fatal(archives)
	}
	f, err := os.Open(archives[0])
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	b, err := io.ReadAll(z)
	if err != nil || !strings.Contains(string(b), "first") {
		t.Fatal(string(b))
	}
	j.prune(now.Add(7 * 24 * time.Hour))
	if _, err = os.Stat(archives[0]); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	path := filepath.Join(j.dir, "events.log")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(err)
	}
	if os.Remove(path) != nil || os.Symlink("other", path) != nil || j.write(entry{}, now) == nil {
		t.Fatal("symlink followed")
	}
}
