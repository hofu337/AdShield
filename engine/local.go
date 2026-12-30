package engine

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const (
	localAllow = 1
	localBlock = 2
	localBytes = 5 << 20
	localRows  = 160000
)

// Reject an entire malformed local edit, never widen a cosmetic or URL rule
// to a domain suffix. Remote subscriptions have a separate, tolerant grammar.
func localNames(file string, data []byte) ([]string, error) {
	if file != "allow.txt" && file != "block.txt" || len(data) > localBytes {
		return nil, invalid
	}
	seen := make(map[string]bool)
	var names []string
	line := 0
	for raw := range strings.SplitSeq(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		line++
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.ContainsAny(raw[:1], "#;!") {
			continue
		}
		if i := strings.IndexByte(raw, '#'); i > 0 && (raw[i-1] == ' ' || raw[i-1] == '\t') {
			raw = strings.TrimSpace(raw[:i])
		}
		if len(raw) >= 64<<10 {
			return nil, fmt.Errorf("%s 第 %d 行过长", file, line)
		}
		fields := strings.Fields(raw)
		switch fields[0] {
		case "0.0.0.0", "127.0.0.1", "::", "::1":
			fields = fields[1:]
		default:
			if len(fields) != 1 {
				return nil, fmt.Errorf("%s 第 %d 行格式无效", file, line)
			}
			if file == "allow.txt" && strings.HasPrefix(raw, "@@||") {
				raw = raw[2:]
			}
			if rest, ok := strings.CutPrefix(raw, "||"); ok {
				fields[0] = strings.TrimSuffix(rest, "^")
			}
		}
		if len(fields) == 0 {
			return nil, fmt.Errorf("%s 第 %d 行格式无效", file, line)
		}
		for _, name := range fields {
			n := host(name)
			if n == "" {
				return nil, fmt.Errorf("%s 第 %d 行域名无效", file, line)
			}
			if !seen[n] {
				seen[n] = true
				names = append(names, n)
				if len(names) > localRows {
					return nil, fmt.Errorf("%s 规则过多", file)
				}
			}
		}
	}
	if len(names) == 0 {
		return nil, fmt.Errorf("%s 没有有效规则", file)
	}
	return names, nil
}

// CheckLocalRules validates the exact bytes to be installed, without writing.
func CheckLocalRules(name string, r io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(r, localBytes+1))
	if err != nil {
		return err
	}
	_, err = localNames(name, data)
	return err
}

// WriteLocalRules validates one complete file before syncing and renaming it.
// Install both files before requesting one reload.
func WriteLocalRules(path string, data []byte) error {
	if _, err := localNames(filepath.Base(path), data); err != nil {
		return err
	}
	return writeAtomic(path, data)
}

func readLocal(path string, before os.FileInfo) ([]string, error) {
	if !before.Mode().IsRegular() || before.Size() > localBytes {
		return nil, fmt.Errorf("%s 需要不超过 5 MiB 的普通文件", filepath.Base(path))
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !os.SameFile(before, info) {
		return nil, fmt.Errorf("%s 读取时已被替换", filepath.Base(path))
	}
	data, err := io.ReadAll(io.LimitReader(f, localBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != before.Size() {
		return nil, fmt.Errorf("%s 读取时大小发生变化", filepath.Base(path))
	}
	return localNames(filepath.Base(path), data)
}

// ReloadLocalRules publishes a single immutable generation for both lists.
// Supplying an upstream (even an empty one) requires both files. Without
// it, legacy configurations may keep using only the console policy.
func (e *Engine) ReloadLocalRules(dir string, upstream ...string) (allow, block int, err error) {
	e.tx.Lock()
	defer e.tx.Unlock()
	previous := e.live.Load()
	addr := previous.upstream
	if len(upstream) > 1 {
		return 0, 0, invalid
	}
	if len(upstream) == 1 {
		addr, err = parseUpstream(upstream[0], e.listen)
		if err != nil {
			return 0, 0, err
		}
	}
	paths := [2]string{filepath.Join(dir, "allow.txt"), filepath.Join(dir, "block.txt")}
	left, aerr := os.Lstat(paths[0])
	right, berr := os.Lstat(paths[1])
	if len(upstream) == 0 && !e.core && previous.local == nil && os.IsNotExist(aerr) && os.IsNotExist(berr) {
		return 0, 0, nil
	}
	if aerr != nil {
		return 0, 0, aerr
	}
	if berr != nil {
		return 0, 0, berr
	}
	white, err := readLocal(paths[0], left)
	if err != nil {
		return 0, 0, err
	}
	black, err := readLocal(paths[1], right)
	if err != nil {
		return 0, 0, err
	}
	idx := new(index)
	idx.add(white, localAllow)
	idx.add(black, localBlock)
	idx.finish()
	for i, before := range []os.FileInfo{left, right} {
		now, err := os.Lstat(paths[i])
		if err != nil || !os.SameFile(before, now) || before.Size() != now.Size() || !before.ModTime().Equal(now.ModTime()) {
			return 0, 0, fmt.Errorf("%s 在加载时发生变化，请重试", filepath.Base(paths[i]))
		}
	}
	if err = e.configurePool(addr); err != nil {
		return 0, 0, err
	}
	next := previous.clone()
	next.local, next.upstream = idx, addr
	next.refreshMembership()
	e.live.Store(next)
	return len(white), len(black), nil
}
