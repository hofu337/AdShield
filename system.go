package main

import (
	"math"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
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
	s := c.Settings

	return object{"cpu": cpu, "memory": percent, "ramMB": ram, "diskMB": disk, "uptime": up, "started": a.started.Unix(), "os": osName(), "arch": runtime.GOARCH, "version": version, "network": network(), "dns": a.e.Running(), "web": s.Web, "dnsAddr": s.DNS, "upstream": s.Upstream, "mode": s.Mode, "service": a.service, "refresh": s.Refresh, "trial": s.Trial, "logLimit": s.Limit, "autoStart": auto}
}
func exists(file string) bool { _, err := os.Stat(file); return err == nil }
