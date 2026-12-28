//go:build dnscore

// The small router build shares the listener, policy index and DNS guard.
// It deliberately has no HTTP listener, model transport or remote feeds.
package main

import (
	"adshield/engine"
	_ "embed"
	"flag"
	"fmt"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
)

//go:embed docs/core/allow.txt
var sampleAllow []byte

//go:embed docs/core/block.txt
var sampleBlock []byte

func initLists(dir string) error {
	// Never repair a missing half by replacing the operator's other list.
	if _, err := os.Lstat(filepath.Join(dir, "core")); !os.IsNotExist(err) {
		return nil
	}
	for _, name := range []string{"allow.txt", "block.txt"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			return nil
		}
	}
	for name, data := range map[string][]byte{"allow.txt": sampleAllow, "block.txt": sampleBlock} {
		if err := engine.WriteLocalRules(filepath.Join(dir, name), data); err != nil {
			return err
		}
	}
	return nil
}

func coreRun() error {
	if len(os.Args) == 2 {
		if handled, err := dnsCommand(os.Args[1]); handled {
			return err
		}
	}
	check := flag.String("check-list", "", "validate allow.txt or block.txt from stdin")
	dir := flag.String("data", "./state", "private rule directory")
	bind := flag.String("dns", "127.0.0.1:5354", "loopback DNS listener")
	up := flag.String("upstream", "127.0.0.1:53", "original resolver")
	service := flag.Bool("service", false, "OpenWrt procd service")
	ver := flag.Bool("version", false, "print version")
	flag.String("web", "", "accepted for procd compatibility, no web listener")
	lan := flag.String("lan-bind", "", "optional LAN socket")
	client := flag.String("lan-client", "", "only allow this IPv4 on the LAN socket")
	flag.Parse()
	if *check != "" && flag.NArg() == 0 {
		return engine.CheckLocalRules(*check, os.Stdin)
	}
	if *ver {
		fmt.Println("AdShield", version)
		return nil
	}
	addr, err := netip.ParseAddrPort(*bind)
	dst, err2 := netip.ParseAddrPort(*up)
	if flag.NArg() != 0 || err != nil || err2 != nil || addr.String() != *bind || dst.String() != *up ||
		!addr.Addr().IsLoopback() || addr.Addr().Is4In6() || addr.Port() < 1024 ||
		dst.Addr().Is4In6() || dst.Addr().Zone() != "" || addr.Addr().Zone() != "" ||
		!(dst.Addr().IsLoopback() || dst.Addr().IsGlobalUnicast()) ||
		dst.Port() == 0 || dst.Port() == addr.Port() && dst.Addr().IsLoopback() {
		return fmt.Errorf("监听或上游不合法，禁止回环自指")
	}
	if err = os.MkdirAll(*dir, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(*dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	if err = initLists(*dir); err != nil {
		return err
	}
	e, err := engine.NewCore(filepath.Join(*dir, "core"), *up)
	if err != nil {
		return err
	}
	defer e.Close()
	a, b, err := e.ReloadLocalRules(*dir)
	if err != nil {
		return err
	}
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP, syscall.SIGUSR1)
	defer signal.Stop(sig)
	if *service && *dir == "/etc/adshield" && *lan == "" &&
		(*bind == "127.0.0.1:5354" || *bind == "[::1]:5354") && (*up == "127.0.0.1:53" || *up == "[::1]:53") {
		e.Gateway = wanOverride
	}
	if err = e.Start(*bind); err != nil {
		return err
	}
	if *lan != "" || *client != "" {
		if err = e.StartClient(*lan, *client); err != nil {
			return err
		}
	} else if *bind == "127.0.0.1:5354" || *bind == "[::1]:5354" {
		if err = e.StartPeer(); err != nil {
			log.Printf("另一协议栈监听不可用，请先检查接入：%v", err)
		}
	}
	log.Printf("AdShield DNS %s，白名单 %d，黑名单 %d", *bind, a, b)
	for {
		select {
		case s := <-sig:
			if !dnsSignal(s, e, *dir) {
				return nil
			}
		case <-e.ListenerLost():
			return fmt.Errorf("DNS 监听意外退出")
		}
	}
}

func main() {
	if err := coreRun(); err != nil {
		log.Fatal(err)
	}
}
