package main

import (
	"encoding/json"
	"fmt"
	"github.com/miekg/dns"
	"math"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type cpuSample struct{ total, idle uint64 }

func proc(name string) string { data, _ := os.ReadFile("/proc/" + name); return string(data) }
func usage() (v cpuSample) {
	fields := strings.Fields(strings.SplitN(proc("stat"), "\n", 2)[0])
	if len(fields) < 6 || fields[0] != "cpu" {
		return
	}
	for i, s := range fields[1:min(len(fields), 9)] {
		n, _ := strconv.ParseUint(s, 10, 64)
		v.total += n
		if i == 3 || i == 4 {
			v.idle += n
		}
	}
	return
}
func memory() (float64, any) {
	var total, free float64
	for l := range strings.SplitSeq(proc("meminfo"), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		v, _ := strconv.ParseFloat(f[1], 64)
		if f[0] == "MemTotal:" {
			total = v
		}
		if f[0] == "MemAvailable:" {
			free = v
		}
	}
	if total == 0 || free == 0 {
		return total / 1024, nil
	}
	return total / 1024, (total - free) * 100 / total
}
func ramMB() float64 { m, _ := memory(); return m }
func osName() string {
	for _, path := range []string{"/etc/openwrt_release", "/etc/os-release"} {
		b, _ := os.ReadFile(path)
		for line := range strings.SplitSeq(string(b), "\n") {
			k, v, _ := strings.Cut(line, "=")
			if k == "DISTRIB_DESCRIPTION" || k == "PRETTY_NAME" {
				return strings.Trim(v, "'\"")
			}
		}
	}
	return runtime.GOOS
}
func network() bool {
	ints, _ := net.Interfaces()
	for _, v := range ints {
		if v.Flags&net.FlagUp != 0 && v.Flags&net.FlagLoopback == 0 {
			if addrs, _ := v.Addrs(); len(addrs) > 0 {
				return true
			}
		}
	}
	return false
}
func exists(file string) bool { _, err := os.Stat(file); return err == nil }
func (a *app) system() object {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.cfg
	m, percent := memory()
	var disk, up, cpu, auto, ram any
	if m > 0 {
		ram = math.Round(m)
	}
	if exists("/etc/init.d/adshield") {
		paths, _ := filepath.Glob("/etc/rc.d/S*adshield")
		auto = len(paths) > 0
	} else if exists("/etc/systemd/system/adshield.service") {
		auto = exists("/etc/systemd/system/multi-user.target.wants/adshield.service")
	}
	var stat syscall.Statfs_t
	if syscall.Statfs(a.dir, &stat) == nil {
		disk = float64(stat.Bavail) * float64(stat.Bsize) / 1048576
	}
	if f := strings.Fields(proc("uptime")); len(f) > 0 {
		n, _ := strconv.ParseFloat(f[0], 64)
		up = int64(n)
	}
	u := usage()
	if a.cpu.total > 0 && u.total > a.cpu.total && u.idle >= a.cpu.idle {
		cpu = max(0., 100-100*float64(u.idle-a.cpu.idle)/float64(u.total-a.cpu.total))
	}
	a.cpu = u
	ai := "off"
	for _, v := range c.Models {
		if v.Enabled {
			ai = v.Status
			if ai == "ok" {
				break
			}
		}
	}
	s := c.Settings
	gateway := ""
	if a.e.Gateway != nil {
		gateway = a.e.Gateway()
	}
	return object{"gateway": gateway, "cpu": cpu, "memory": percent, "ramMB": ram, "diskMB": disk, "uptime": up, "started": a.started.Unix(), "os": osName(), "arch": runtime.GOARCH, "version": version, "network": network(), "dns": a.e.Running(), "ai": ai, "web": s.Web, "dnsAddr": s.DNS, "lanClient": a.lanClient, "lanBind": a.lanBind, "upstream": s.Upstream, "mode": s.Mode, "service": a.service, "refresh": s.Refresh, "trial": s.Trial, "logLimit": s.Limit, "autoStart": auto}
}
func probe(server string, timeout time.Duration) bool {
	q := new(dns.Msg).SetQuestion("example.com.", dns.TypeA)
	c := &dns.Client{Timeout: timeout}
	ans, _, err := c.Exchange(q, server)
	if err != nil || ans == nil || !ans.Response || ans.Rcode != dns.RcodeSuccess || ans.Truncated || len(ans.Question) != 1 || ans.Question[0] != q.Question[0] {
		return false
	}
	for _, rr := range ans.Answer {
		if a, ok := rr.(*dns.A); ok && !a.A.IsUnspecified() {
			return true
		}
	}
	return false
}
func (a *app) diagnose(b []byte) (any, error) {
	select {
	case a.diagnostic <- struct{}{}:
		defer func() { <-a.diagnostic }()
	default:
		return nil, conflict
	}
	var req struct{ Servers []string }
	if json.Unmarshal(b, &req) != nil || len(req.Servers) > 6 {
		return nil, bad
	}
	a.mu.Lock()
	s := a.cfg.Settings
	a.mu.Unlock()
	managed := a.e.Gateway != nil && a.e.Gateway() != ""
	if managed {
		s.Upstream = a.e.Gateway()
	}
	servers := []string{a.actual.DNS, s.Upstream}
	seen := map[string]bool{a.actual.DNS: true, s.Upstream: true}
	for _, v := range req.Servers {
		if ip, err := netip.ParseAddr(v); err == nil {
			v = netip.AddrPortFrom(ip, 53).String()
		}
		if _, ok := address(v, false); !ok {
			return nil, bad
		}
		if !seen[v] {
			servers = append(servers, v)
			seen[v] = true
		}
	}
	hardware := a.networkHardware()
	ports := hardware["interfaces"].([]networkPort)
	resolv, _ := os.ReadFile("/etc/resolv.conf")
	v4 := familyInfo(ports, string(resolv), proc("net/route"), false)
	v6 := familyInfo(ports, string(resolv), proc("net/ipv6_route"), true)
	results := make([]object, len(servers))
	var wg sync.WaitGroup
	wg.Go(func() {
		if managed {
			a.measureFamily(&v4, dns.TypeA, a.actual.DNS)
		} else {
			a.testFamily(&v4, dns.TypeA)
		}
	})
	wg.Go(func() {
		if managed {
			a.measureFamily(&v6, dns.TypeAAAA, a.actual.DNS)
		} else {
			a.testFamily(&v6, dns.TypeAAAA)
		}
	})
	for i, server := range servers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var total time.Duration
			n := 0
			for j := 0; j < 3; j++ {
				start := time.Now()
				var ok bool
				if i == 0 {
					m, _ := a.e.DiagnosticQuery(false, dns.TypeA, 2*time.Second)
					ok = diagnosticAddress(m, false)
				} else {
					ok = probe(server, 2*time.Second)
				}
				if ok {
					total += time.Since(start)
					n++
				}
			}
			var ms any
			if n > 0 {
				ms = math.Round(float64(total)/float64(n)/10000) / 100
			}
			results[i] = object{"server": server, "ms": ms, "success": n * 100 / 3, "loss": 100 - n*100/3}
		}()
	}
	wg.Wait()
	issues := []string{}
	if !network() {
		issues = append(issues, "network_down")
	}
	if !a.e.Running() || results[0]["success"] != 100 {
		issues = append(issues, "dns_failed")
	}
	if results[1]["success"] != 100 {
		issues = append(issues, "upstream_failed")
	}
	if s.DNS == s.Upstream || s.Upstream == a.actual.DNS {
		issues = append(issues, "loop")
	}
	if s.DNS != a.actual.DNS && (!available("tcp", s.DNS) || !available("udp", s.DNS)) || s.Web != a.actual.Web && !available("tcp", s.Web) {
		issues = append(issues, "port_conflict")
	}
	a.e.Log("network", fmt.Sprintf("DNS probe %d servers %v", len(results), issues))
	return object{"results": results, "issues": issues, "hardware": hardware, "ipv4": v4, "ipv6": v6}, nil
}
