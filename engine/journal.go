package engine

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const journalSize = 50 << 20

type journal struct {
	dir     string
	limit   int64
	pending chan entry
	done    chan struct{}
}

func newJournal(dir string) *journal {
	j := &journal{dir: dir, limit: journalSize, pending: make(chan entry, 256), done: make(chan struct{})}
	go j.run()
	return j
}
func (j *journal) run() {
	defer close(j.done)
	j.prune(time.Now())
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	var lastError time.Time
	for {
		select {
		case now := <-tick.C:
			j.prune(now)
		case row, ok := <-j.pending:
			if !ok {
				return
			}
			if err := j.write(row, time.Now()); err != nil {
				if row.Category == "audit" {
					log.Print("audit ", row.Message)
				}
				if time.Since(lastError) > time.Minute {
					log.Print("事件日志写入失败，请检查磁盘空间和权限")
					lastError = time.Now()
				}
			}
		}
	}
}
func (j *journal) write(row entry, now time.Time) error {
	b, err := json.Marshal(row)
	if err != nil {
		return err
	}
	path := filepath.Join(j.dir, "events.log")
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return os.ErrInvalid
		}
		if info.Size() > 0 && info.Size()+int64(len(b)+1) > j.limit {
			archive := path + "." + now.UTC().Format("20060102T150405.000000000Z")
			if err = os.Rename(path, archive); err != nil {
				return err
			}
			if err = compressLog(archive); err != nil {
				return err
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	end := f.Close()
	if err != nil {
		return err
	}
	return end
}
func compressLog(path string) error {
	in, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.CreateTemp(filepath.Dir(path), ".events-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	z := gzip.NewWriter(out)
	_, err = io.Copy(z, in)
	if e := z.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = out.Sync()
	}
	if e := out.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(out.Name(), path+".gz")
	}
	if err != nil {
		return err
	}
	return os.Remove(path)
}
func (j *journal) prune(now time.Time) {
	entries, _ := os.ReadDir(j.dir)
	for _, file := range entries {
		stamp, ok := strings.CutPrefix(file.Name(), "events.log.")
		if !ok || !file.Type().IsRegular() {
			continue
		}
		when, err := time.Parse("20060102T150405.000000000Z", strings.TrimSuffix(stamp, ".gz"))
		if err != nil {
			continue
		}
		path := filepath.Join(j.dir, file.Name())
		if now.Sub(when) >= 7*24*time.Hour {
			_ = os.Remove(path)
		} else if !strings.HasSuffix(stamp, ".gz") {
			_ = compressLog(path)
		}
	}
}
