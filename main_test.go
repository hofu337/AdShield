//go:build !dnscore

package main

import (
	"adshield/engine"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) *app {
	t.Helper()
	s := settings{Web: "127.0.0.1:8088", DNS: "127.0.0.1:5354", Upstream: "127.0.0.1:53", Mode: "dnsmasq", Refresh: 5, Limit: 1000}
	a, err := newApp(t.TempDir(), s, true)
	if err != nil {
		t.Fatal(err)
	}
	a.e, err = engine.New(filepath.Join(a.dir, "dns"), s.Upstream)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.e.Close)
	if err = a.e.Restore([]byte(`{"Black":{},"White":{},"Feeds":[],"Auto":true}`)); err != nil {
		t.Fatal(err)
	}
	return a
}
func enc(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
func post(a *app, op string, b any, cookie, csrf string, mods ...func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", "http://"+a.actual.Web+"/api/"+op, bytes.NewReader(enc(b)))
	r.RemoteAddr = "192.168.2.55:54545"
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", "http://"+a.actual.Web)
	r.Header.Set("X-CSRF", csrf)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: cookieName, Value: cookie})
	}
	for _, f := range mods {
		f(r)
	}
	w := httptest.NewRecorder()
	a.handler().ServeHTTP(w, r)
	return w
}
func expect(t *testing.T, w *httptest.ResponseRecorder, code int) object {
	t.Helper()
	if w.Code != code {
		t.Fatalf("got %d, expected %d", w.Code, code)
	}
	var row object
	if json.Unmarshal(w.Body.Bytes(), &row) != nil {
		t.Fatal("invalid response")
	}
	return row
}
func login(t *testing.T, a *app, password string) (string, string) {
	w := post(a, "login", object{"username": "root", "password": password}, "", "")
	out := expect(t, w, 200)
	c := w.Result().Cookies()[0]
	if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/api/" || c.MaxAge != 0 {
		t.Fatal("unsafe cookie")
	}
	return c.Value, out["csrf"].(string)
}
func TestSessionIsolationAndPassword(t *testing.T) {
	a := fixture(t)
	id, csrf := login(t, a, "password")
	expect(t, post(a, "system", object{}, "", ""), 401)
	expect(t, post(a, "rule", object{}, id, ""), 403)
	expect(t, post(a, "session", object{}, id, "", func(r *http.Request) { r.RemoteAddr = "192.168.2.56:45" }), 401)
	expect(t, post(a, "system", object{}, id, csrf, func(r *http.Request) { r.RemoteAddr = "8.8.8.8:9999" }), 403)
	expect(t, post(a, "system", object{}, id, csrf, func(r *http.Request) { r.Header.Set("Origin", "https://example.invalid") }), 403)
	expect(t, post(a, "system", object{}, id, csrf, func(r *http.Request) { r.Host = "localhost.example" }), 403)
	expect(t, post(a, "pause", object{"seconds": 3}, id, csrf), 200)
	expect(t, post(a, "pause", object{"seconds": 0}, id, csrf), 200)
	expect(t, post(a, "password", object{"current": "wrong", "password": "12345678", "confirm": "12345678"}, id, csrf), 403)
	expect(t, post(a, "password", object{"current": "password", "password": "12345678", "confirm": "different"}, id, csrf), 400)
	expect(t, post(a, "password", object{"current": "password", "password": "密密密", "confirm": "密密密"}, id, csrf), 400)
	old, oldCSRF := login(t, a, "password")
	secretText := secret(18)
	expect(t, post(a, "password", object{"current": "password", "password": secretText, "confirm": secretText}, id, csrf), 200)
	expect(t, post(a, "system", object{}, old, oldCSRF), 401)
	expect(t, post(a, "session", object{}, id, csrf), 401)
	expect(t, post(a, "login", object{"username": "root", "password": "password"}, "", ""), 401)
	id, csrf = login(t, a, secretText)
	expect(t, post(a, "logout", object{}, id, csrf), 200)
	expect(t, post(a, "session", object{}, id, csrf), 401)
	b, err := os.ReadFile(filepath.Join(a.dir, "admin.json"))
	if err != nil || bytes.Contains(b, []byte(secretText)) {
		t.Fatal("password written to disk")
	}
}
func TestRateExpiryAndTraversal(t *testing.T) {
	a := fixture(t)
	id, csrf := login(t, a, "password")
	s := a.sessions[id]
	s.Until = time.Now().Add(-time.Minute)
	a.sessions[id] = s
	expect(t, post(a, "session", object{}, id, csrf), 401)
	for i := 0; i < 6; i++ {
		if a.limited("192.168.2.55") {
			t.Fatal(i)
		}
	}
	expect(t, post(a, "login", object{"username": "root", "password": "password"}, "", ""), 429)
	for _, p := range []string{"/%2e%2e/secret.key", "/admin.json", "/../main.go", "/%5cconfig.go", "/locale/../../admin.json"} {
		req := httptest.NewRequest("GET", "http://"+a.actual.Web+p, nil)
		req.RemoteAddr = "127.0.0.1:4040"
		w := httptest.NewRecorder()
		a.handler().ServeHTTP(w, req)
		if w.Code != 404 || w.Header().Get("Content-Security-Policy") == "" {
			t.Fatal(p, w.Code)
		}
	}
}
func TestCrashRecoveryAndCheckpoints(t *testing.T) {
	a := fixture(t)
	old := a.backup()
	s := old.Settings
	s.Refresh = 13
	if a.configure("settings", enc(s)) == nil {
		t.Fatal("unconfirmed")
	}
	if err := a.configure("settings", enc(struct {
		settings
		Confirm bool
	}{s, true})); err != nil {
		t.Fatal(err)
	}
	if a.cfg.Settings.Refresh != 13 {
		t.Fatal("not applied")
	}
	damaged := a.backup()
	damaged.Policy = json.RawMessage("{}")
	if a.configure("restore", enc(object{"confirm": true, "backup": damaged})) == nil {
		t.Fatal("corrupt backup accepted")
	}
	if prev, err := a.previous(); err != nil || prev.Settings.Refresh != 5 {
		t.Fatal("lost checkpoint")
	}
	if err := a.configure("rollback", []byte(`{"confirm":true}`)); err != nil || a.cfg.Settings.Refresh != 5 {
		t.Fatal("rollback", err)
	}
	if err := atomicWrite(filepath.Join(a.dir, "pending.json"), enc(old)); err != nil {
		t.Fatal(err)
	}
	a.cfg.Settings.Refresh = 99
	if _, err := a.e.Action("rule", []byte(`{"kind":"black","action":"add","domains":["demo.test"],"enabled":true}`)); err != nil {
		t.Fatal(err)
	}
	if err := a.recoverSettings(); err != nil || !bytes.Equal(enc(old), enc(a.backup())) {
		t.Fatal("crash recovery", err)
	}
	if exists(filepath.Join(a.dir, "pending.json")) {
		t.Fatal("journal not finalized")
	}
}
func TestPrivateModelAndBrowser(t *testing.T) {
	a := fixture(t)
	id, csrf := login(t, a, "password")
	key := secret(28)
	cfg := object{"action": "save", "name": "test", "group": "global", "url": "https://example.org/v1/chat/completions", "key": key, "model": "example", "paid": true, "currency": "USD"}
	expect(t, post(a, "model", cfg, id, csrf), 200)
	m := a.cfg.Models[0]
	if m.Enabled || m.Model != "example" {
		t.Fatal("paid model default")
	}
	clearKey, err := a.decrypt(m)
	if clearKey != key || err != nil {
		t.Fatal("local key decryption")
	}
	m.URL = "https://example.com"
	if _, err = a.decrypt(m); err == nil {
		t.Fatal("key reused on changed URL")
	}
	if _, _, err = a.call(m.ID, nil); err != conflict {
		t.Fatal("unauthorized paid test")
	}
	for _, op := range []string{"models", "logs", "backup"} {
		w := post(a, op, object{}, id, csrf)
		expect(t, w, 200)
		if strings.Contains(w.Body.String(), key) || strings.Contains(w.Body.String(), m.Key) {
			t.Fatal("key disclosure", op)
		}
	}
	for _, path := range []string{"admin.json", "secret.key"} {
		path = filepath.Join(a.dir, path)
		b, err := os.ReadFile(path)
		f, e := os.Stat(path)
		if err != nil || e != nil || f.Mode().Perm() != 0600 || bytes.Contains(b, []byte(key)) {
			t.Fatal(path)
		}
	}
	expect(t, post(a, "extension", object{"count": 1}, id, csrf), 403)
	token := a.cfg.BrowserToken
	auth := func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+token) }
	expect(t, post(a, "extension", object{"count": 2}, "", "", auth), 200)
	stats := expect(t, post(a, "stats", object{}, id, csrf), 200)
	if stats["browser"] != float64(2) || stats["total"] != float64(0) {
		t.Fatal("stats mix")
	}
	expect(t, post(a, "saveBrowser", object{"rotate": true}, id, csrf), 200)
	expect(t, post(a, "extension", object{"count": 2}, "", "", auth), 403)
}
func TestBindAndRemotePolicy(t *testing.T) {
	for _, v := range []string{"0.0.0.0:8088", "[::]:8088", "8.8.8.8:8088", "localhost:8088", "127.0.0.1:0", "[::ffff:192.168.1.1]:53"} {
		if _, ok := address(v, true); ok {
			t.Fatal(v)
		}
	}
	for _, v := range []string{"127.0.0.1:443", "192.168.1.1:443", "[::1]:443", "169.254.169.254:443", "100.64.0.1:443", "198.18.0.1:443"} {
		if publicOnly("tcp", v, nil) == nil {
			t.Fatal(v)
		}
	}
}

func TestDashboardAndResponseErrors(t *testing.T) {
	a := fixture(t)
	id, csrf := login(t, a, "password")
	query := object{"period": "24h", "region": "all"}
	expect(t, post(a, "dashboard", query, "", ""), 401)
	expect(t, post(a, "dashboard", query, id, ""), 403)
	expect(t, post(a, "dashboard", object{"period": "invalid"}, id, csrf), 400)
	combined := expect(t, post(a, "dashboard", query, id, csrf), 200)
	for _, pair := range [][2]string{{"stats", "stats"}, {"history", "trend"}} {
		other := expect(t, post(a, pair[1], query, id, csrf), 200)
		if !bytes.Equal(enc(combined[pair[0]]), enc(other)) {
			t.Fatalf("different %s", pair[0])
		}
	}
	if combined["sys"].(map[string]any)["version"] != version {
		t.Fatal("wrong system version")
	}
	if expect(t, post(a, "clientRules", object{"action": "list"}, id, csrf), 200) == nil {
		t.Fatal("null client rules")
	}
	w := httptest.NewRecorder()
	send(w, 200, object{"unsupported": make(chan int)})
	if expect(t, w, 500)["error"] != "failed" {
		t.Fatal("serialization failure reported as successful")
	}
}

func TestLinkRequiresExplicitConsent(t *testing.T) {
	a := new(app)
	for _, req := range []string{`{}`, `{"action":"undo"}`, `{"action":"apply","confirm":true}`, `{"action":"apply","token":"` + strings.Repeat("a", 64) + `"}`, `{"action":"exec","confirm":true}`} {
		if _, err := a.dnsLink([]byte(req)); err != bad {
			t.Fatal(req)
		}
	}
}

func TestLoopbackPeerIsNotAnUpstream(t *testing.T) {
	s := settings{Web: "127.0.0.1:8088", DNS: "127.0.0.1:5354", Upstream: "127.0.0.1:53", Mode: "dnsmasq", Refresh: 5, Limit: 100}
	if !s.canLink() || !s.valid() {
		t.Fatal("default link rejected")
	}
	for _, up := range []string{"[::1]:5354", "[::ffff:127.0.0.1]:5354", "127.0.0.1:5354"} {
		s.Upstream = up
		if s.canLink() || s.valid() {
			t.Fatal("recursive upstream", up)
		}
	}
	s.Upstream = "127.0.0.1:53"
	s.Trial = "192.168.1.7"
	if s.canLink() {
		t.Fatal("single client trial must not enable network-wide forwarding")
	}
}
