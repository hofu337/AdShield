//go:build !dnscore

// AdShield, a LAN-only DNS filter and management server.
package main

import (
	"adshield/engine"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/netutil"
	"io"
	"io/fs"
	"log"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

//go:embed web
var assets embed.FS

type session struct {
	IP, CSRF       string
	Until, Started time.Time
}
type throttle struct {
	attempts int
	until    time.Time
}

const cookieName = "adshield_sid"

func (a *app) limited(ip string) bool {
	now := time.Now()
	for k, v := range a.limits {
		if !v.until.After(now) {
			delete(a.limits, k)
		}
	}
	v := a.limits[ip]
	if len(a.limits) >= 512 || v.attempts >= 6 {
		return true
	}
	if v.attempts == 0 {
		v.until = now.Add(time.Minute)
	}
	v.attempts++
	a.limits[ip] = v
	return false
}
func send(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	// Encode before committing a success status, even for a failed metric.
	payload, err := json.Marshal(v)
	if err != nil {
		status = http.StatusInternalServerError
		payload = []byte(`{"error":"failed"}`)
	}
	w.WriteHeader(status)
	_, _ = w.Write(append(payload, '\n'))
}
func fail(w http.ResponseWriter, status int, s string) { send(w, status, object{"error": s}) }
func (a *app) authenticate(w http.ResponseWriter, r *http.Request, ip, op string, b []byte) bool {
	a.auth.Lock()
	defer a.auth.Unlock()
	var p struct{ Username, Password, Current, Confirm string }
	now := time.Now()
	for k, v := range a.sessions {
		if now.After(v.Until) || now.Sub(v.Started) > 12*time.Hour {
			delete(a.sessions, k)
		}
	}
	var id string
	if c, err := r.Cookie(cookieName); err == nil {
		id = c.Value
	}
	cookie := func(value string, maxAge int) {
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, HttpOnly: true, Secure: r.TLS != nil, SameSite: http.SameSiteStrictMode, Path: "/api/", MaxAge: maxAge})
	}
	if op == "login" || op == "password" {
		if json.Unmarshal(b, &p) != nil || len(p.Password) > 72 || len(p.Current) > 72 {
			fail(w, 400, "invalid")
			return false
		}
	}
	if op == "login" {
		if a.limited(ip) {
			fail(w, 429, "limited")
			return false
		}
		a.mu.Lock()
		hash := a.cfg.PasswordHash
		a.mu.Unlock()
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(p.Password)) != nil || p.Username != "root" {
			a.e.Log("auth", "login failed "+ip)
			fail(w, 401, "unauthorized")
			return false
		}
		delete(a.limits, ip)
		delete(a.sessions, id)
		if len(a.sessions) >= 64 {
			fail(w, 429, "limited")
			return false
		}
		id = secret(32)
		a.sessions[id] = session{ip, secret(32), now.Add(30 * time.Minute), now}
		cookie(id, 0)
		a.e.Log("auth", "login "+ip)
	}
	s, ok := a.sessions[id]
	if !ok || s.IP != ip {
		fail(w, 401, "unauthorized")
		return false
	}
	if op == "login" || op == "session" {
		send(w, 200, object{"username": "root", "csrf": s.CSRF})
		return false
	}
	if !same(r.Header.Get("X-CSRF"), s.CSRF) {
		fail(w, 403, "forbidden")
		return false
	}
	s.Until = now.Add(30 * time.Minute)
	a.sessions[id] = s
	switch op {
	case "logout":
		delete(a.sessions, id)
		cookie("", -1)
		a.e.Log("auth", "logout "+ip)
		send(w, 200, object{})
		return false
	case "password":
		if utf8.RuneCountInString(p.Password) < 8 || p.Confirm != p.Password {
			fail(w, 400, "invalid")
			return false
		}
		if a.limited(ip) {
			fail(w, 429, "limited")
			return false
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		c := a.cfg
		if bcrypt.CompareHashAndPassword([]byte(c.PasswordHash), []byte(p.Current)) != nil {
			fail(w, 403, "forbidden")
			return false
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(p.Password), 11)
		c.PasswordHash = string(hash)
		if err != nil || a.save(c) != nil {
			fail(w, 500, "failed")
			return false
		}
		clear(a.sessions)
		delete(a.limits, ip)
		cookie("", -1)
		a.e.Log("auth", "password changed")
		send(w, 200, object{})
		return false
	}
	return true
}
func (a *app) handler() http.Handler {
	root, _ := fs.Sub(assets, "web")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self'; script-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil || !local(peer.Addr()) || r.Host != a.actual.Web {
			fail(w, 403, "forbidden")
			return
		}
		ip := peer.Addr().Unmap().String()
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if r.Method != "GET" && r.Method != "HEAD" {
				http.Error(w, "", 405)
				return
			}
			file := strings.TrimPrefix(r.URL.Path, "/")
			if file == "" {
				file = "index.html"
			}
			if !fs.ValidPath(file) || strings.Contains(file, "\\") {
				http.NotFound(w, r)
				return
			}
			f, err := root.Open(file)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			defer f.Close()
			ra, ok := f.(io.ReadSeeker)
			if !ok {
				http.NotFound(w, r)
				return
			}
			if strings.HasSuffix(file, ".webp") {
				h.Set("Cache-Control", "private,max-age=86400")
				h.Set("Content-Type", "image/webp")
			}
			http.ServeContent(w, r, file, time.Time{}, ra)
			return
		}
		op := strings.TrimPrefix(r.URL.Path, "/api/")
		ext := op == "extension"
		if !ext {
			scheme := "http"
			if r.TLS != nil {
				scheme = "https"
			}
			if o := r.Header.Get("Origin"); o != "" && o != scheme+"://"+r.Host {
				fail(w, 403, "forbidden")
				return
			}
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				fail(w, 403, "forbidden")
				return
			}
		}
		ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if r.Method != "POST" || ct != "application/json" {
			fail(w, 400, "invalid")
			return
		}
		var limit int64 = 4096
		if op == "restore" || op == "rule" || op == "saveBrowser" {
			if !a.authenticate(w, r, ip, op, nil) {
				return
			}
			limit = 2 << 20
			if op == "restore" {
				limit = 20 << 20
			}
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil || !json.Valid(b) || !strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
			fail(w, 400, "invalid")
			return
		}
		if ext {
			a.extension(w, r, ip, b)
			return
		}
		if limit == 4096 && !a.authenticate(w, r, ip, op, b) {
			return
		}
		result, err := a.action(op, b)
		if err != nil {
			switch err.Error() {
			case "invalid":
				fail(w, 400, "invalid")
			case "conflict":
				fail(w, 409, "conflict")
			default:
				fail(w, 500, "failed")
			}
			return
		}
		if result == nil {
			result = object{}
		}
		send(w, 200, result)
	})
}
func (a *app) dnsLink(body []byte) (any, error) {
	var r linkRequest
	if json.Unmarshal(body, &r) != nil {
		return nil, bad
	}
	switch r.Action {
	case "check":
	case "apply", "undo":
		if !r.Confirm || len(r.Token) != 64 {
			return nil, bad
		}
	default:
		return nil, bad
	}
	if !a.service || a.lanClient != "" || a.e.Gateway == nil {
		return linkStatus{State: "standalone", Rules: a.e.LoadedDomains()}, nil
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s := a.cfg.Settings
	if r.Action != "undo" && a.e.Gateway() == "" && (s.DNS != a.actual.DNS || s.Upstream != a.actual.Upstream || !s.canLink()) {
		return linkStatus{State: "custom", Rules: a.e.LoadedDomains()}, nil
	}
	out, err := guardRequest(r)
	if err != nil {
		return linkStatus{State: "unavailable", Rules: a.e.LoadedDomains()}, nil
	}
	if r.Action != "check" {
		a.e.Log("network", "dnsmasq "+r.Action+" "+out.State)
	}
	out.Rules = a.e.LoadedDomains()
	return out, nil
}

func (a *app) action(op string, b []byte) (any, error) {
	switch op {
	case "dashboard":
		// One authenticated round trip for each refresh. Keep individual APIs for
		// older clients and use the same filters and validation as the trend view.
		history, err := a.e.Action("trend", b)
		if err != nil {
			return nil, err
		}
		stats, err := a.e.Action("stats", nil)
		if err != nil {
			return nil, err
		}
		return object{"sys": a.system(), "stats": stats, "history": history}, nil
	case "system":
		return a.system(), nil
	case "settings", "restore", "rollback":
		return nil, a.configure(op, b)
	case "backup":
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.backup(), nil
	case "models":
		return a.modelList(), nil
	case "model":
		return a.modelAction(b)
	case "routers":
		return a.routerAction(b)
	case "dnsLink":
		return a.dnsLink(b)
	case "diagnose":
		return a.diagnose(b)
	case "browser", "saveBrowser":
		a.mu.Lock()
		defer a.mu.Unlock()
		c := a.cfg
		if op == "saveBrowser" {
			var req struct {
				filters
				Rotate bool
			}
			if json.Unmarshal(b, &req) != nil || !req.filters.valid() {
				return nil, bad
			}
			c.Filters = req.filters
			if req.Rotate {
				c.BrowserToken = secret(32)
			}
			if err := a.save(c); err != nil {
				return nil, err
			}
			a.e.Log("config", "browser rules updated")
		}
		return object{"token": c.BrowserToken, "selectors": c.Filters.Selectors, "patterns": c.Filters.Patterns}, nil
	case "restart":
		if !a.service {
			return nil, bad
		}
		time.AfterFunc(time.Second, func() {
			select {
			case a.restart <- struct{}{}:
			default:
			}
		})
		return nil, nil
	case "clientRules", "pause", "rules", "rule", "stats", "observe", "trend", "subscriptions", "subscription", "logs", "clearLogs":
		return a.e.Action(op, b)
	}
	return nil, bad
}
func (a *app) extension(w http.ResponseWriter, r *http.Request, ip string, b []byte) {
	var report struct{ Count int }
	a.mu.Lock()
	c := a.cfg
	a.mu.Unlock()
	if !same(r.Header.Get("Authorization"), "Bearer "+c.BrowserToken) {
		fail(w, 403, "forbidden")
		return
	}
	if json.Unmarshal(b, &report) != nil || report.Count < 0 || report.Count > 100000 {
		fail(w, 400, "invalid")
		return
	}
	if report.Count > 0 {
		data, _ := json.Marshal(object{"count": report.Count, "device": ip})
		if _, err := a.e.Action("browserHit", data); err != nil {
			fail(w, 400, "invalid")
			return
		}
	}
	send(w, 200, c.Filters)
}
func (a *app) listen() (net.Listener, error) {
	l, err := net.Listen("tcp", a.actual.Web)
	if err != nil {
		return nil, err
	}
	if err = a.e.Start(a.actual.DNS); err != nil {
		l.Close()
		return nil, err
	}
	return netutil.LimitListener(l, 32), nil
}
func run() (int, error) {
	if len(os.Args) == 2 {
		if handled, err := dnsCommand(os.Args[1]); handled {
			if err != nil {
				return 1, err
			}
			return 0, nil
		}
	}
	var dir, cert, key, module, lanBind, lanClient string
	var undoPolicy bool
	var s settings
	var service, ver bool
	flag.StringVar(&dir, "data", "./state", "private data directory")
	flag.StringVar(&s.Web, "web", "127.0.0.1:8088", "initial LAN HTTP address")
	flag.StringVar(&s.DNS, "dns", "127.0.0.1:5354", "initial DNS listener")
	flag.StringVar(&s.Upstream, "upstream", "127.0.0.1:53", "initial upstream DNS")
	flag.StringVar(&s.Mode, "mode", "dnsmasq", "dnsmasq, adguard or external")
	flag.BoolVar(&service, "service", false, "supervisor restarts on exit 75")
	flag.StringVar(&cert, "tls-cert", "", "TLS certificate file")
	flag.StringVar(&key, "tls-key", "", "TLS private key file")
	flag.BoolVar(&ver, "version", false, "print version")
	flag.StringVar(&module, "update-policy", "", "update signed recognition or ai data only")
	flag.BoolVar(&undoPolicy, "rollback-policy", false, "restore the previous signed policy")
	flag.StringVar(&lanBind, "lan-bind", "", "optional private IPv4 DNS endpoint for a selected LAN client")
	flag.StringVar(&lanClient, "lan-client", "", "only accept this IPv4 on the additional listener")
	flag.Parse()
	if module != "" || undoPolicy {
		if err := changePolicy(dir, module, undoPolicy); err != nil {
			return 1, fmt.Errorf("策略校验或更新失败，保留当前设置: %w", err)
		}
		fmt.Println("策略文件已核验并处理，运行中的服务将在一分钟内重新加载。")
		return 0, nil
	}
	if ver {
		fmt.Println("AdShield", version)
		return 0, nil
	}
	if (cert == "") != (key == "") {
		return 1, bad
	}
	s.Refresh = 5
	s.Limit = 1000
	if m := ramMB(); m > 0 && m <= 256 {
		s.Limit = 300
		debug.SetMemoryLimit(int64(m * 1024 * 1024 * 0.35))
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return 1, err
	}
	lock, err := os.OpenFile(filepath.Join(dir, ".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return 1, err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return 1, err
	}
	a, err := newApp(dir, s, service)
	if err != nil {
		return 1, err
	}
	a.e, err = engine.New(filepath.Join(dir, "dns"), a.actual.Upstream)
	if err != nil {
		return 1, err
	}
	defer a.e.Close()
	defer monitorPolicies(dir, a.e)()
	if err = a.recoverSettings(); err != nil {
		return 1, err
	}
	if _, _, err = a.e.ReloadLocalRules(dir); err != nil {
		return 1, err
	}
	a.actual = a.cfg.Settings
	a.cpu = usage()
	a.e.Configure(a.actual.Trial, a.actual.Limit)
	// Set the guard before each bind, including a fallback to prior settings.
	setGateway := func() {
		a.e.Gateway = nil
		if service && dir == "/etc/adshield" && lanBind == "" && a.actual.canLink() {
			a.e.Gateway = wanOverride
		}
	}
	setGateway()
	l, err := a.listen()
	if err != nil {
		prev, readErr := a.previous()
		if readErr != nil || !prev.Settings.valid() || prev.Settings == a.actual {
			return 1, err
		}
		a.actual = prev.Settings
		a.e.Configure(a.actual.Trial, a.actual.Limit)
		a.e.SetUpstream(a.actual.Upstream)
		setGateway()
		if l, err = a.listen(); err != nil {
			return 1, err
		}
		c := a.cfg
		c.Settings = a.actual
		if err = a.save(c); err != nil {
			l.Close()
			return 1, err
		}
		a.e.Log("error", "listener unavailable, restored previous settings")
	}
	if a.e.Gateway != nil && a.actual.canLink() {
		if err := a.e.StartPeer(); err != nil {
			a.e.Log("network", "secondary loopback unavailable")
		}
	}
	if lanBind != "" && lanClient != "" {
		if a.actual.DNS != "127.0.0.1:5354" || a.actual.Upstream != "127.0.0.1:53" ||
			a.actual.Trial != "" && a.actual.Trial != lanClient || a.e.StartClient(lanBind, lanClient) != nil {
			a.e.Log("error", "LAN client listener unavailable")
		} else {
			a.lanBind, a.lanClient = lanBind, lanClient
		}
	}
	a.e.SetAdvisor(a.advise)
	a.e.Log("system", "AdShield "+version+" started")
	log.Println("AdShield", version, "web", a.actual.Web, "DNS", a.actual.DNS)
	srv := &http.Server{Handler: a.handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	done := make(chan error, 1)
	go func() {
		if cert != "" {
			done <- srv.ServeTLS(l, cert, key)
		} else {
			done <- srv.Serve(l)
		}
	}()
	sig := make(chan os.Signal, 4)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGUSR1)
	defer signal.Stop(sig)
	code := 0
	for {
		select {
		case err = <-done:
			if !errors.Is(err, http.ErrServerClosed) {
				return 1, err
			}
		case received := <-sig:
			if dnsSignal(received, a.e, dir) {
				continue
			}
		case <-a.e.ListenerLost():
			log.Print("DNS listener stopped unexpectedly, requesting supervisor restart")
			code = 75
		case <-a.restart:
			code = 75
		}
		break
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
	return code, nil
}
func main() {
	code, err := run()
	if err != nil {
		log.Print(err)
	}
	os.Exit(code)
}
