package upstream

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
)

const maxPeers = 8

type target struct {
	addr       string
	serverName string
	httpsURL   string
	doq        bool
	regions    []netip.Prefix
}

// Validate parses an ordered list of upstreams. TLS identity and dial address
// are kept separate so bootstrap never requires the host's DNS resolver.
func Validate(spec string, guard func(string) error) error {
	_, err := targets(spec, guard)
	return err
}

func targets(spec string, guard func(string) error) ([]target, error) {
	if spec == "" {
		return nil, nil
	}
	if guard == nil || len(spec) > 65536 || strings.Count(spec, ",") >= maxPeers {
		return nil, errors.New("请配置上游地址检查器并限制上游数量")
	}
	var out []target
	fallback := false
	for entry := range strings.SplitSeq(spec, ",") {
		t, err := parse(strings.TrimSpace(entry))
		if err == nil {
			err = guard(t.addr)
		}
		if err != nil {
			return nil, fmt.Errorf("第 %d 个 DNS 上游无效，%w", len(out)+1, err)
		}
		fallback = fallback || len(t.regions) == 0
		out = append(out, t)
	}
	if !fallback {
		return nil, errors.New("请至少保留一个不限定来源网段的上游")
	}
	return out, nil
}

func parse(s string) (target, error) {
	var t target
	if raw, rest, ok := strings.Cut(s, "]@"); ok && strings.HasPrefix(raw, "[") {
		for value := range strings.SplitSeq(raw[1:], "|") {
			p, err := netip.ParsePrefix(value)
			if err != nil || p != p.Masked() || p.Addr().Is4In6() || p.Bits() == 0 || len(t.regions) >= 1024 {
				return t, errors.New("地区网段须填写规范 CIDR，每个上游最多 1024 个")
			}
			t.regions = append(t.regions, p)
		}
		s = rest
	}
	bad := errors.New("请填写 IP、IP 端点或附带固定 IP 的 TLS / HTTPS / QUIC 地址")
	var a netip.AddrPort
	if ip, err := netip.ParseAddr(s); err == nil {
		a = netip.AddrPortFrom(ip, 53)
	} else if v, err := netip.ParseAddrPort(s); err == nil {
		a = v
	} else {
		u, err := url.Parse(s)
		if err != nil || (u.Scheme != "tls" && u.Scheme != "https" && u.Scheme != "quic") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") {
			return t, bad
		}
		host := u.Hostname()
		ip, err := netip.ParseAddr(host)
		if err != nil {
			if !validHost(host) {
				return t, bad
			}
			ip, err = netip.ParseAddr(u.Fragment)
			if err != nil {
				return t, errors.New("加密上游使用主机名时，须在地址末尾添加 # 和固定 IP")
			}
		} else if u.Fragment != "" {
			return t, bad
		}
		t.doq = u.Scheme == "quic"
		t.serverName = host
		u.Fragment = ""
		u.RawFragment = ""
		port := uint64(853)
		if u.Scheme == "https" {
			if u.Path == "" {
				u.Path = "/dns-query"
			}
			t.httpsURL = u.String()
			port = 443
		} else if u.Path != "" {
			return t, bad
		}
		if u.Port() != "" {
			port, err = strconv.ParseUint(u.Port(), 10, 16)
			if err != nil {
				return t, bad
			}
		}
		a = netip.AddrPortFrom(ip, uint16(port))
	}
	if a.Port() == 0 || a.Addr().Is4In6() || a.Addr().Zone() != "" || !(a.Addr().IsGlobalUnicast() || a.Addr().IsLoopback()) {
		return t, bad
	}
	t.addr = a.String()
	return t, nil
}

func validHost(host string) bool {
	if len(host) > 253 {
		return false
	}
	for part := range strings.SplitSeq(host, ".") {
		if len(part) == 0 || len(part) > 63 || part[0] == '-' || part[len(part)-1] == '-' {
			return false
		}
		for _, c := range part {
			if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// Admin-provided GeoIP prefixes select a group only when the entire
// anonymized subnet fits. Shorter ECS data is never expanded to guess a host.
func (t *target) match(src netip.Prefix) int {
	if len(t.regions) == 0 {
		return 0
	}
	best := -1
	for _, p := range t.regions {
		if p.Bits() <= src.Bits() && p.Contains(src.Addr()) {
			best = max(best, p.Bits())
		}
	}
	return best
}
