package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"adshield/engine"
	"adshield/netguard"
	"adshield/upstream"
)

const version = "4.0.0"

func endpoint(v string, port uint16) string {
	if v == "loopback" {
		v = "127.0.0.1"
	}
	if ip, err := netip.ParseAddr(v); err == nil {
		return netip.AddrPortFrom(ip, port).String()
	}
	return v
}
func loadSettings(dir string) (settings, error) {
	var s settings
	f, err := os.OpenFile(filepath.Join(dir, "adshield.conf"), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return s, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return s, errors.New("需要小型普通配置文件")
	}
	b, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil || int64(len(b)) != info.Size() {
		return s, errors.New("读取配置失败或内容发生变化")
	}
	values := map[string]string{}
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if _, seen := values[k]; !ok || seen || (k != "listen" && k != "console" && k != "upstream" && k != "trust_relay") {
			return s, fmt.Errorf("adshield.conf 第 %d 行存在重复或无效配置", i+1)
		}
		values[k] = strings.TrimSpace(v)
	}
	if _, ok := values["upstream"]; !ok {
		return s, errors.New("请明确填写 upstream，留空可关闭转发")
	}
	if _, ok := values["console"]; !ok {
		values["console"] = "loopback"
	}
	s = settings{DNS: endpoint(values["listen"], 5354), Web: endpoint(values["console"], 8088), Upstream: endpoint(values["upstream"], 53), Mode: "external", Refresh: 5, Limit: 1000}
	if v, ok := values["trust_relay"]; ok {
		if v != "true" && v != "false" {
			return s, errors.New("trust_relay 只接受 true 或 false")
		}
		s.TrustRelay = v == "true"
	}
	if s.DNS == netguard.IPv6 {
		s.DNS = netguard.IPv4
	}
	if s.DNS != netguard.IPv4 {
		return s, errors.New("DNS 只接受双栈回环监听，请手动将 listen 改为 loopback")
	}
	if s.Upstream != "" {
		if err = upstream.Validate(s.Upstream, netguard.ValidateUpstream); err != nil {
			return s, err
		}
	}
	if !s.valid() {
		return s, errors.New("请核对地址，监听须用回环或私网地址，控制台、DNS 与上游不能互相指向")
	}
	return s, nil
}
func preflight(s settings) error {
	if !available("tcp", s.Web) {
		return errors.New("控制台监听地址不可用或已被占用，请调整 console 或停用冲突服务")
	}
	if !available("tcp", s.DNS) || !available("udp", s.DNS) || !available("udp", netguard.IPv6) || !available("tcp", netguard.IPv6) {
		return errors.New("DNS 监听地址不可用或已被占用，请检查代理或去广告插件，避免同时监听")
	}
	return nil
}
func loadRules(e *engine.Engine, dir string, s settings) error {
	n, m, err := e.ReloadLocalRules(dir, s.Upstream)
	if err != nil {
		return err
	}
	e.TrustRelay(s.TrustRelay)
	log.Printf("本地白名单 %d 条，黑名单 %d 条", n, m)
	if s.Upstream == "" {
		log.Print("上游留空，仅按已加载的名单拦截，其余查询返回 SERVFAIL（NO_UPSTREAM）")
	}
	return nil
}
func serve(dir string, s settings, sig <-chan os.Signal) error {
	a, err := newApp(filepath.Join(dir, "state"), s, true)
	if err != nil {
		return err
	}
	a.e, err = engine.New(filepath.Join(a.dir, "dns"), s.Upstream)
	if err != nil {
		return err
	}
	defer a.e.Close()
	if err = loadRules(a.e, dir, s); err != nil {
		return err
	}
	if err = a.recoverSettings(); err != nil {
		return err
	}
	if a.cfg.Resolver != nil {
		if err = a.e.SetUpstream(a.cfg.Settings.Upstream); err != nil {
			return err
		}
		if err = a.e.ConfigureResolver(a.cfg.Resolver.ResolverOptions); err != nil {
			return err
		}
	}
	if a.cfg.Protocols != nil {
		if err = a.startProtocols(*a.cfg.Protocols); err != nil {
			a.e.Log("error", "加密 DNS 未启动，请检查证书、私钥和监听占用")
		}
	}
	defer a.encrypted.shutdown()
	a.cpu = usage()
	a.e.Configure(a.cfg.Settings.Trial, a.cfg.Settings.Limit)
	pipe := os.NewFile(3, "update-request")
	if pipe == nil {
		return errors.New("缺少更新控制通道")
	}
	defer pipe.Close()
	a.software.request = func(tag string) error { _, err := fmt.Fprintln(pipe, tag); return err }
	l, err := a.listen()
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: a.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 25 * time.Second, WriteTimeout: 65 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	done := make(chan error, 1)
	go func() { done <- srv.Serve(l) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if srv.Shutdown(ctx) != nil {
			srv.Close()
		}
	}()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go a.schedule(ctx)
	parentGone := make(chan struct{})
	go func() {
		defer close(parentGone)
		reader := bufio.NewScanner(os.Stdin)
		for reader.Scan() {
			a.software.result(reader.Text())
		}
	}()
	for {
		select {
		case <-a.e.ListenerLost():
			return errors.New("DNS 监听或请求处理异常，退出并请求守护进程恢复")
		case <-parentGone:
			return nil
		case err := <-done:
			return err
		case <-a.restart:
			_, err = fmt.Fprintln(pipe, "restart")
			if err != nil {
				return err
			}
		case v := <-sig:
			switch v {
			case syscall.SIGHUP:
				a.e.Log("audit", "signal reload_rules")
				if err := a.reloadLocal(); err != nil {
					log.Printf("重载失败，保留原配置和名单。%v", err)
				}
			case syscall.SIGUSR2:
				queued := a.e.RefreshFeeds()
				a.e.Log("audit", "cron refresh_rules")
				log.Printf("按条件检查订阅，已排队 %d 项", queued)
			case syscall.SIGUSR1:
				data, _ := json.Marshal(a.e.DNSStats())
				log.Printf("DNS %s", data)
			default:
				return nil
			}
		}
	}
}

func run() error {
	dir := flag.String("data", "/etc/adshield", "配置和名单目录")
	check := flag.Bool("check", false, "检查配置与两份名单后退出")
	ready := flag.Bool("preflight", false, "启动前检查配置、名单及监听占用")
	list := flag.String("check-list", "", "从标准输入检查 allow.txt 或 block.txt")
	ver := flag.Bool("version", false, "显示版本")
	health := flag.Bool("health", false, "检查本地控制台及 DNS 监听")
	console := flag.Bool("console", false, "查询控制台网址")
	managed := flag.Bool("service", false, "以独立服务账号运行 DNS 和控制台")
	worker := flag.Bool("worker", false, "内部服务进程")
	var u upgradeOptions
	flag.StringVar(&u.tag, "upgrade", "", "确认安装的纯数字新版本")
	flag.StringVar(&u.archive, "archive", "", "本地 ARM64 归档")
	flag.StringVar(&u.sums, "sums", "", "本地 SHA256SUMS")
	flag.Parse()
	if flag.NArg() != 0 {
		return errors.New("请用 -h 查看用法")
	}
	if *ver {
		fmt.Println("AdShield", version)
		return nil
	}
	if *list != "" {
		return engine.CheckLocalRules(*list, os.Stdin)
	}
	path, err := filepath.Abs(*dir)
	if err != nil {
		return err
	}
	s, err := loadSettings(path)
	if err != nil {
		return err
	}
	if *console {
		fmt.Println("http://" + s.Web + "/")
		return nil
	}
	if *health {
		return checkHealth(s.Web, version, 0)
	}
	if *check || *ready {
		tmp, err := os.MkdirTemp("", "adshield-check-*")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		e, err := engine.NewCore(tmp, s.Upstream)
		if err != nil {
			return err
		}
		defer e.Close()
		if err = loadRules(e, path, s); err != nil {
			return err
		}
		if *ready {
			return preflight(s)
		}
		return nil
	}
	sig := make(chan os.Signal, 8)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGUSR1, syscall.SIGUSR2)
	defer signal.Stop(sig)
	if *worker {
		return serve(path, s, sig)
	}
	if (u.tag != "" || u.archive != "" || u.sums != "") && (u.tag == "" || u.archive == "" || u.sums == "") {
		return errors.New("本地升级需要同时指定 -upgrade、-archive 和 -sums")
	}
	if err = preflight(s); err != nil {
		return err
	}
	return supervise(path, s, *managed, u, sig)
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
