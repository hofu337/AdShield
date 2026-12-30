package main

import (
	"adshield/netguard"
	"errors"
	"io"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const relayDir = "/etc/adshield-failover"
const relayServers = relayDir + "/servers"
const filteredServers = "server=127.0.0.1#5354\nserver=::1#5354\n"

var errRelay = errors.New("请检查管理员配置的后备 DNS 和专用 servers-file 权限")

// The directory and both files are manually provisioned by the administrator.
// No global resolver, UCI, route, gateway or firewall settings are written.
func relayFile(path string, mode int) (*os.File, error) {
	f, err := os.OpenFile(path, mode|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&022 != 0 || info.Size() > 512 || info.Sys().(*syscall.Stat_t).Uid != 0 || info.Sys().(*syscall.Stat_t).Nlink != 1 {
		f.Close()
		return nil, errRelay
	}
	return f, nil
}
func nativeServer(value string) (string, error) {
	ip, port, ok := strings.Cut(strings.TrimSpace(value), "#")
	a, err := netip.ParseAddr(ip)
	if err != nil || a.Is4In6() || a.Zone() != "" || a.String() != ip {
		return "", errRelay
	}
	if !ok {
		port = "53"
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 || netguard.ValidateUpstream(netip.AddrPortFrom(a, uint16(n)).String()) != nil {
		return "", errRelay
	}
	return "server=" + ip + "#" + strconv.FormatUint(n, 10) + "\n", nil
}
func usesRelay(args []string) bool {
	for i, arg := range args {
		if arg == "--servers-file="+relayServers {
			return true
		}
		if arg != "-C" || i+1 >= len(args) {
			continue
		}
		path := args[i+1]
		if filepath.Dir(path) != "/var/etc" || !strings.HasPrefix(filepath.Base(path), "dnsmasq.conf.") {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<20 || info.Sys().(*syscall.Stat_t).Uid != 0 {
			continue
		}
		if b, err := os.ReadFile(path); err == nil && strings.Contains("\n"+string(b)+"\n", "\nservers-file="+relayServers+"\n") {
			return true
		}
	}
	return false
}
func reloadMatchingRelay() error {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return err
	}
	found := false
	for _, ent := range entries {
		pid, err := strconv.Atoi(ent.Name())
		if err != nil || pid <= 1 {
			continue
		}
		dir := "/proc/" + ent.Name()
		exe, err := os.Readlink(dir + "/exe")
		if err != nil || exe != "/usr/sbin/dnsmasq" && exe != "/sbin/dnsmasq" {
			continue
		}
		cmd, err := os.ReadFile(dir + "/cmdline")
		if err == nil && usesRelay(strings.Split(string(cmd), "\x00")) {
			if err = syscall.Kill(pid, syscall.SIGHUP); err != nil {
				return err
			}
			found = true
		}
	}
	if !found {
		return errors.New("专用服务器列表已写入，未找到与之匹配的 dnsmasq 实例")
	}
	return nil
}
func relayEnabled() bool {
	dir, err := os.Lstat(relayDir)
	return err == nil && dir.IsDir() && dir.Mode().Perm()&022 == 0 && dir.Sys().(*syscall.Stat_t).Uid == 0
}
func setRelay(active bool) error {
	if !relayEnabled() {
		return errRelay
	}
	f, err := relayFile(relayDir+"/native", os.O_RDONLY)
	if err != nil {
		return err
	}
	b, err := io.ReadAll(io.LimitReader(f, 513))
	f.Close()
	if err != nil {
		return err
	}
	native, err := nativeServer(string(b))
	if err != nil {
		return err
	}
	current, err := relayFile(relayServers, os.O_RDWR)
	if err != nil {
		return err
	}
	defer current.Close()
	prior, err := io.ReadAll(io.LimitReader(current, 513))
	if err != nil || string(prior) != native && string(prior) != filteredServers {
		return errRelay
	}
	target := native
	if active {
		target = filteredServers
	}
	// Keep the inode already bind-mounted in procd's dnsmasq jail. Only send
	// SIGHUP after a complete write and fsync. Restore previous bytes on error.
	write := func(data []byte) error {
		if _, err := current.WriteAt(data, 0); err != nil {
			return err
		}
		if err := current.Truncate(int64(len(data))); err != nil {
			return err
		}
		return current.Sync()
	}
	if string(prior) != target {
		if err = write([]byte(target)); err != nil {
			return errors.Join(err, write(prior))
		}
	}
	return reloadMatchingRelay()
}
func switchRelay(active bool) {
	if err := setRelay(active); err != nil {
		log.Printf("DNS 故障切换失败，%v", err)
		return
	}
	if active {
		log.Print("已恢复双栈过滤转发")
	} else {
		log.Print("已切换至管理员指定的后备解析器")
	}
}
