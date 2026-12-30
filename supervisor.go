package main

import (
	"adshield/update"
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type upgradeOptions struct{ tag, archive, sums string }
type workerProcess struct {
	cmd      *exec.Cmd
	done     chan error
	requests chan string
	reply    *os.File
}

func checkHealth(web, expected string, pid int) error {
	client := http.Client{Timeout: 800 * time.Millisecond, Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get("http://" + web + "/health")
	if err != nil {
		return errors.New("控制台无法连接，请检查服务和监听占用")
	}
	defer resp.Body.Close()
	var h struct {
		Version string
		DNS     bool
		PID     int
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 2048)).Decode(&h) != nil || h.Version != expected || !h.DNS || h.PID < 1 || pid != 0 && pid != h.PID {
		return errors.New("本地进程、程序版本或 DNS 监听未通过健康检查")
	}
	return nil
}
func (p *workerProcess) start(exe, dir string, cred *syscall.Credential) error {
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer w.Close()
	input, reply, err := os.Pipe()
	if err != nil {
		r.Close()
		return err
	}
	defer input.Close()
	cmd := exec.Command(exe, "-worker", "-data", dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: cred}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = input, os.Stdout, os.Stderr
	cmd.ExtraFiles = []*os.File{w}
	if err = cmd.Start(); err != nil {
		r.Close()
		reply.Close()
		return err
	}
	requests := make(chan string, 1)
	done := make(chan error, 1)
	*p = workerProcess{cmd, done, requests, reply}
	go func() { done <- cmd.Wait() }()
	go func() {
		defer r.Close()
		scan := bufio.NewScanner(r)
		scan.Buffer(make([]byte, 128), 128)
		for scan.Scan() {
			select {
			case requests <- scan.Text():
			default:
			}
		}
	}()
	return nil
}
func (p *workerProcess) stop() error {
	if p.cmd == nil {
		return nil
	}
	defer p.reply.Close()
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.done:
	case <-time.After(6 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
	*p = workerProcess{}
	return nil
}
func (p *workerProcess) healthy(web, expected string) error {
	if p.cmd == nil {
		return errors.New("没有活动进程")
	}
	deadline := time.Now().Add(12 * time.Second)
	for {
		err := checkHealth(web, expected, p.cmd.Process.Pid)
		if err == nil || time.Now().After(deadline) {
			return err
		}
		select {
		case exit := <-p.done:
			p.done <- exit
			return errors.New("新进程启动失败，请检查配置和监听占用")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// Only installed services have a root-owned integrity marker. Refresh it
// after switching the program, before declaring the transaction healthy.
func serviceMarker(exe, dir string) error {
	if exe != "/usr/sbin/adshield" || dir != "/etc/adshield" {
		return errors.New("服务安装位置不匹配")
	}
	const init = "/etc/init.d/adshield"
	path := filepath.Join(dir, ".standalone")
	old, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	script, err := os.ReadFile(init)
	if err != nil {
		return err
	}
	tail := fmt.Sprintf("%x  %s\n", sha256.Sum256(script), init)
	if !strings.HasSuffix(string(old), "\n"+tail) {
		return errors.New("启动项校验未通过")
	}
	f, err := os.Open(exe)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil {
		return err
	}
	return atomicWrite(path, []byte(fmt.Sprintf("%x  %s\n%s", h.Sum(nil), exe, tail)))
}
func serviceCredential() (*syscall.Credential, error) {
	account, err := user.Lookup("adshield")
	if err != nil {
		return nil, err
	}
	uid, e1 := strconv.ParseUint(account.Uid, 10, 32)
	gid, e2 := strconv.ParseUint(account.Gid, 10, 32)
	if e1 != nil || e2 != nil || uid == 0 || gid == 0 {
		return nil, errors.New("独立账号无效，拒绝提权启动")
	}
	return &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid)}, nil
}
func supervise(dir string, s settings, managed bool, u upgradeOptions, sig <-chan os.Signal) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	lock, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer lock.Close()
	if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		return errors.New("配置目录已被其他实例占用")
	}
	var cred *syscall.Credential
	if managed {
		if exe != "/usr/sbin/adshield" || dir != "/etc/adshield" {
			return errors.New("独立服务路径无效")
		}
		cred, err = serviceCredential()
		if err != nil {
			return err
		}
	} else if exe == "/usr/sbin/adshield" && dir == "/etc/adshield" {
		return errors.New("已安装实例请使用 -service 降权运行")
	}
	var child workerProcess
	defer child.stop()
	start := func() error {
		child.stop()
		cfg, err := loadSettings(dir)
		if err != nil {
			return err
		}
		if cfg.Web != s.Web || cfg.DNS != s.DNS {
			return errors.New("监听地址已修改，请先单独重启服务")
		}
		if err = preflight(cfg); err != nil {
			return err
		}
		return child.start(exe, dir, cred)
	}
	target := update.Target{Binary: exe, ConfigDir: dir, BackupDir: dir + "-backups", Stop: child.stop, Restart: start, Health: func(v string) error {
		if err := child.healthy(s.Web, v); err != nil {
			return err
		}
		if managed {
			return serviceMarker(exe, dir)
		}
		return nil
	}}
	if u.tag != "" {
		backup, err := update.Local(context.Background(), version, u.tag, u.archive, u.sums, target)
		if backup != "" {
			log.Printf("升级备份 %s", backup)
		}
		if err == nil {
			log.Print("新版本健康检查通过，请按原方式启动服务")
		}
		return err
	}
	relay := managed && relayEnabled()
	if relay {
		defer switchRelay(false)
	}
	if err = start(); err != nil {
		return err
	}
	if relay {
		if err = child.healthy(s.Web, version); err != nil {
			return err
		}
		if s.Upstream != "" {
			switchRelay(true)
		} else {
			switchRelay(false)
		}
	}
	current := version
	for {
		select {
		case v := <-sig:
			switch v {
			case syscall.SIGHUP, syscall.SIGUSR1, syscall.SIGUSR2:
				_ = child.cmd.Process.Signal(v)
			default:
				return nil
			}
		case err := <-child.done:
			child.reply.Close()
			child = workerProcess{}
			if err != nil {
				return fmt.Errorf("独立服务退出，%w", err)
			}
			return nil
		case tag := <-child.requests:
			if tag == "restart" {
				if err = start(); err != nil {
					return err
				}
				continue
			}
			// The worker can only request a version. The supervisor chooses the fixed
			// repository, verifies it again, and never accepts paths or commands.
			err = child.healthy(s.Web, current)
			if err == nil {
				var cfg settings
				cfg, err = loadSettings(dir)
				if err == nil && (cfg.Web != s.Web || cfg.DNS != s.DNS) {
					err = errors.New("监听配置已变化，请先重启服务")
				}
			}
			if err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
				var backup string
				backup, err = update.Install(ctx, current, tag, target)
				cancel()
				if backup != "" {
					log.Printf("升级备份 %s", backup)
				}
			}
			if err != nil {
				log.Printf("更新未完成，%v", err)
				if child.cmd == nil {
					return err
				}
				_, _ = fmt.Fprintln(child.reply, strings.ReplaceAll(err.Error(), "\n", " "))
			} else {
				current = tag
				log.Printf("已更新至 %s，健康检查通过", current)
			}
		}
	}
}
