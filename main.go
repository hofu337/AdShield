package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"adshield/engine"
)

const version = "0.3.0"

func report(e *engine.Engine) {
	listen, forward, a, b := e.Settings()
	log.Printf("监听地址 %s，白名单 %d，黑名单 %d", listen, a, b)
	if !forward {
		log.Print("上游留空，仅拦截本地黑名单，其余查询返回 SERVFAIL（NO_UPSTREAM）")
	}
}

func run() error {
	dir := flag.String("data", "/etc/adshield", "配置和名单目录")
	check := flag.Bool("check", false, "检查配置与两份名单后退出")
	list := flag.String("check-list", "", "从标准输入检查 allow.txt 或 block.txt")
	ver := flag.Bool("version", false, "显示版本")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("请用 -h 查看用法")
	}
	if *ver {
		fmt.Println("AdShield", version)
		return nil
	}
	if *list != "" {
		return engine.CheckLocalRules(*list, os.Stdin)
	}
	e, err := engine.New(*dir)
	if err != nil {
		return err
	}
	defer e.Close()
	if *check {
		report(e)
		return nil
	}
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGUSR1)
	defer signal.Stop(sig)
	if err = e.Start(); err != nil {
		return err
	}
	report(e)
	for {
		select {
		case <-e.ListenerLost():
			return fmt.Errorf("DNS 监听意外退出")
		case s := <-sig:
			switch s {
			case syscall.SIGHUP:
				if err = e.Reload(); err != nil {
					log.Printf("重载失败，保留原配置和名单：%v", err)
				} else {
					report(e)
				}
			case syscall.SIGUSR1:
				data, _ := json.Marshal(e.DNSStats())
				log.Printf("DNS %s", data)
			default:
				return nil
			}
		}
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
