// AdShield, a LAN-only DNS filter and management server.
package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/net/netutil"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"os"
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

func same(x, y string) bool { return x != "" && subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1 }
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
	var p struct {
		Username, Password, Old, Confirm string
		Enabled                          bool
	}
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
		if json.Unmarshal(b, &p) != nil || len(p.Password) > 72 || len(p.Old) > 72 {
			fail(w, 400, "invalid")
			return false
		}
	}
	a.mu.Lock()
	hash := a.cfg.PasswordHash
	a.mu.Unlock()
	if op == "login" || op == "session" && hash == "" && a.sessions[id].IP != ip {
		if a.limited(ip) {
			fail(w, 429, "limited")
			return false
		}
		if hash != "" && (bcrypt.CompareHashAndPassword([]byte(hash), []byte(p.Password)) != nil || p.Username != "root") {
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
		send(w, 200, object{"username": "root", "csrf": s.CSRF, "passwordEnabled": hash != ""})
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
		if p.Enabled && (utf8.RuneCountInString(p.Password) < 8 || p.Confirm != p.Password) {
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
		if c.PasswordHash != "" && bcrypt.CompareHashAndPassword([]byte(c.PasswordHash), []byte(p.Old)) != nil {
			fail(w, 403, "forbidden")
			return false
		}
		var err error
		c.PasswordHash = ""
		if p.Enabled {
			var newHash []byte
			newHash, err = bcrypt.GenerateFromPassword([]byte(p.Password), 11)
			c.PasswordHash = string(newHash)
		}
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
		if r.URL.Path == "/health" && r.Method == "GET" {
			if !a.e.Running() {
				fail(w, 503, "dns")
				return
			}
			send(w, 200, object{"version": version, "dns": true, "pid": os.Getpid()})
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if r.Method != "GET" && r.Method != "HEAD" {
				http.Error(w, "", 405)
				return
			}
			file := strings.TrimPrefix(r.URL.Path, "/")
			if file == "" {
				file = "index.html"
			}
			if strings.HasPrefix(file, "_") || !fs.ValidPath(file) || strings.Contains(file, "\\") {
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
		{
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
		auditOp := op
		if mutation(op) {
			audit := &auditResponse{ResponseWriter: w}
			w = audit
			defer func() {
				if auditOp != "" {
					a.audit(auditOp, ip, audit.code)
				}
			}()
			if values := r.Header.Values("X-Requested-With"); len(values) != 1 || values[0] != "XMLHttpRequest" {
				fail(w, http.StatusForbidden, "forbidden")
				return
			}
		}
		var limit int64 = 4096
		if op == "restore" || op == "rule" || op == "bypass" || op == "telemetry" || op == "protection" {
			if !a.authenticate(w, r, ip, op, nil) {
				return
			}
			limit = 2 << 20
			if op == "protection" {
				limit = 256 << 10
			}
			if op == "bypass" || op == "telemetry" {
				limit = 32 << 10
			}
			if op == "restore" {
				limit = 20 << 20
			}
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
		if err != nil || !json.Valid(b) || !strings.HasPrefix(strings.TrimSpace(string(b)), "{") {
			fail(w, 400, "invalid")
			return
		}
		if limit == 4096 && !a.authenticate(w, r, ip, op, b) {
			return
		}
		auditOp = auditOperation(op, b)
		result, err := a.action(op, b)
		if err != nil {
			switch {
			case errors.Is(err, syscall.EADDRINUSE):
				fail(w, 409, "listenConflict")
			case errors.Is(err, errProtocolCertificate):
				fail(w, 400, "tlsMissing")
			case err.Error() == "invalid":
				fail(w, 400, "invalid")
			case err.Error() == "conflict":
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
func (a *app) action(op string, b []byte) (any, error) {
	switch op {
	case "dashboard":
		stats, err := a.e.Action("stats", nil)
		if err != nil {
			return nil, err
		}
		var req struct{ Hours int }
		if json.Unmarshal(b, &req) != nil {
			return nil, bad
		}
		return object{"sys": a.system(), "stats": stats, "metrics": a.e.Metrics(req.Hours)}, nil
	case "system":
		return a.system(), nil
	case "settings", "restore", "rollback":
		return nil, a.configure(op, b)
	case "backup":
		a.mu.Lock()
		defer a.mu.Unlock()
		return a.backup(), nil
	case "dhcp":
		return a.dhcpAction(b)
	case "protocols":
		return a.protocolAction(b)
	case "resolver":
		return a.resolverAction(b)
	case "software":
		return a.softwareAction(b)
	case "diagnostics":
		return a.diagnosticsBundle(), nil
	case "reload":
		var req struct{ Confirm bool }
		if json.Unmarshal(b, &req) != nil || !req.Confirm {
			return nil, bad
		}
		if err := a.reloadLocal(); err != nil {
			if errors.Is(err, conflict) {
				return nil, conflict
			}
			return nil, bad
		}
		return nil, nil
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
	case "protection", "telemetry", "bypass", "pause", "rules", "rule", "stats", "subscriptions", "subscription", "logs", "clearLogs":
		return a.e.Action(op, b)
	}
	return nil, bad
}
func (a *app) listen() (net.Listener, error) {
	l, err := net.Listen("tcp", a.actual.Web)
	if err != nil {
		return nil, errors.New("控制台地址不可用，请检查本机地址或其他服务是否占用")
	}
	if err = a.e.Start(a.actual.DNS); err != nil {
		l.Close()
		return nil, err
	}
	return netutil.LimitListener(l, 32), nil
}
