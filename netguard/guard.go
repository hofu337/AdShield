// Package netguard owns the DNS loopback and forwarding boundary. It does not
// change resolver settings, routes, firewall rules or kernel limits.
package netguard

import (
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	IPv4   = "127.0.0.1:5354"
	IPv6   = "[::1]:5354"
	Buffer = 1 << 20
)

var errLoop = errors.New("上游指回本机，请使用独立解析器")

var interfaces struct {
	sync.Mutex
	until time.Time
	addrs map[netip.Addr]bool
}

// ValidateUpstream is also called before dialing. Cache interface addresses
// briefly so an interface change is noticed without a route dump per query.
func ValidateUpstream(endpoint string) error {
	ap, err := netip.ParseAddrPort(endpoint)
	ip := ap.Addr().Unmap()
	if err != nil || ap.Port() == 0 || ip.Zone() != "" || (!ip.IsLoopback() && !ip.IsGlobalUnicast()) || ip == netip.AddrFrom4([4]byte{255, 255, 255, 255}) {
		return errors.New("上游地址无效")
	}
	if ip.IsLoopback() {
		if ap.Port() == 53 || ap.Port() == 5354 {
			return errLoop
		}
		return nil
	}
	interfaces.Lock()
	defer interfaces.Unlock()
	if now := time.Now(); !now.Before(interfaces.until) {
		rows, err := net.InterfaceAddrs()
		if err != nil {
			return errors.New("本机接口自检失败，拒绝转发")
		}
		current := make(map[netip.Addr]bool, len(rows))
		for _, row := range rows {
			if p, err := netip.ParsePrefix(row.String()); err == nil {
				current[p.Addr().Unmap()] = true
			}
		}
		interfaces.addrs = current
		interfaces.until = now.Add(5 * time.Second)
	}
	if interfaces.addrs[ip] {
		return errLoop
	}
	return nil
}

// Local questions bypass policy and caches. They are still forwarded only to
// the administrator's explicit upstream. dnsmasq answers DHCP names itself.
func Local(name string, ptr bool) bool {
	if ptr {
		return true
	}
	n := strings.ToLower(strings.TrimSuffix(name, "."))
	if !strings.Contains(n, ".") {
		return true
	}
	for _, suffix := range []string{"lan", "local", "home.arpa", "localhost", "in-addr.arpa", "ip6.arpa"} {
		if n == suffix || strings.HasSuffix(n, "."+suffix) {
			return true
		}
	}
	return false
}

// SocketBuffers requests 1 MiB in each direction, subject to host maxima.
// Apply before listen, and again to accepted TCP connections.
func SocketBuffers(_, _ string, c syscall.RawConn) error {
	var setErr error
	err := c.Control(func(fd uintptr) {
		for _, opt := range []int{syscall.SO_RCVBUF, syscall.SO_SNDBUF} {
			if e := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, opt, Buffer); e != nil {
				// Some kernels return ENOBUFS instead of clamping a large request.
				// Report a constrained buffer to the caller, leaving the socket usable.
				setErr = e
			}
		}
	})
	if err != nil {
		return err
	}
	return setErr
}
