package engine

import (
	"fmt"
	"io"
	"net/netip"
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
// to a domain suffix.
func localNames(file string, data []byte) ([]string, error) {
	if file != "allow.txt" && file != "block.txt" || len(data) > localBytes {
		return nil, fmt.Errorf("名单名称无效或超过 5 MiB")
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

func readLocal(path string, before os.FileInfo) ([]byte, error) {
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
	return data, nil
}

type policy struct {
	listen, upstream string
	local            *index
	allow, block     int
}

func parseSettings(b []byte) (*policy, error) {
	if len(b) > 4096 {
		return nil, fmt.Errorf("adshield.conf 超过 4 KiB")
	}
	values := map[string]string{}
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if _, seen := values[key]; !ok || seen || (key != "listen" && key != "upstream") {
			return nil, fmt.Errorf("adshield.conf 第 %d 行存在重复或无效配置", i+1)
		}
		values[key] = strings.TrimSpace(val)
	}
	listen, err := netip.ParseAddrPort(values["listen"])
	if err != nil || listen.Port() < 1024 || listen.Addr().Is4In6() || listen.Addr().Zone() != "" ||
		!(listen.Addr().IsLoopback() || listen.Addr().IsPrivate()) {
		return nil, fmt.Errorf("listen 必须为回环或私网 IP，端口须在 1024 到 65535 之间")
	}
	p := &policy{listen: listen.String()}
	if _, ok := values["upstream"]; !ok {
		return nil, fmt.Errorf("缺少 upstream 配置项，如需禁用转发请明确设置 upstream=")
	}
	if values["upstream"] == "" {
		return p, nil
	}
	up, err := netip.ParseAddrPort(values["upstream"])
	if err != nil || up.Port() == 0 || up.Addr().Zone() != "" || up.Addr().Is4In6() ||
		!(up.Addr().IsLoopback() || up.Addr().IsGlobalUnicast()) {
		return nil, fmt.Errorf("upstream 需要 IP:端口 或 [IPv6]:端口，留空可关闭转发")
	}
	if up == listen {
		return nil, fmt.Errorf("上游不能指向自身监听地址")
	}
	p.upstream = up.String()
	return p, nil
}

// Reload publishes both lists and the upstream together. A rejected edit
// leaves the running listener and its last complete policy untouched.
func (e *Engine) Reload() error {
	e.tx.Lock()
	defer e.tx.Unlock()
	paths := [3]string{"adshield.conf", "allow.txt", "block.txt"}
	var before [3]os.FileInfo
	for i, name := range paths {
		paths[i] = filepath.Join(e.dir, name)
		info, err := os.Lstat(paths[i])
		if err != nil {
			return err
		}
		before[i] = info
	}
	cfg, err := readLocal(paths[0], before[0])
	if err != nil {
		return err
	}
	p, err := parseSettings(cfg)
	if err != nil {
		return err
	}
	if prev := e.live.Load(); prev != nil && p.listen != prev.listen {
		return fmt.Errorf("监听地址变化需要重启 AdShield，本次配置未生效")
	}
	p.local = new(index)
	for i, mask := range []uint64{localAllow, localBlock} {
		path := paths[i+1]
		data, err := readLocal(path, before[i+1])
		if err != nil {
			return err
		}
		names, err := localNames(filepath.Base(path), data)
		if err != nil {
			return err
		}
		p.local.add(names, mask)
		if mask == localAllow {
			p.allow = len(names)
		} else {
			p.block = len(names)
		}
	}
	p.local.finish()
	for i, info := range before {
		after, err := os.Lstat(paths[i])
		if err != nil || !os.SameFile(info, after) || info.Size() != after.Size() || !info.ModTime().Equal(after.ModTime()) {
			return fmt.Errorf("%s 在加载时发生变化，请重试", filepath.Base(paths[i]))
		}
	}
	e.live.Store(p)
	return nil
}
