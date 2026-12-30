package main

import (
	"adshield/engine"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) *app {
	t.Helper()
	s := settings{Web: "127.0.0.1:8088", DNS: "127.0.0.1:5354", Upstream: "192.0.2.15:53", Mode: "external", Refresh: 5, Limit: 1000}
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
	r.Header.Set("X-Requested-With", "XMLHttpRequest")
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
func TestDashboardAndResponseErrors(t *testing.T) {
	a := fixture(t)
	id, csrf := direct(t, a)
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
func direct(t *testing.T, a *app) (string, string) {
	t.Helper()
	w := post(a, "session", object{}, "", "")
	v := expect(t, w, 200)
	if v["passwordEnabled"] != false {
		t.Fatal("direct access should be default")
	}
	return w.Result().Cookies()[0].Value, v["csrf"].(string)
}
func TestPasswordModes(t *testing.T) {
	a := fixture(t)
	expect(t, post(a, "session", object{}, "", "", func(r *http.Request) { r.Header.Set("Origin", "https://untrusted.invalid") }), 403)
	id, x := direct(t, a)
	p := "temporary-test-password"
	expect(t, post(a, "password", object{"enabled": true, "password": p, "confirm": p}, id, x), 200)
	expect(t, post(a, "session", object{}, id, x), 401)
	expect(t, post(a, "login", object{"username": "root", "password": "wrong"}, "", ""), 401)
	id, x = login(t, a, p)
	expect(t, post(a, "password", object{"enabled": false, "old": "wrong"}, id, x), 403)
	expect(t, post(a, "password", object{"enabled": false, "old": p}, id, x), 200)
	direct(t, a)
}
func TestConfirmedUpdate(t *testing.T) {
	a := fixture(t)
	id, x := direct(t, a)
	call := func(v object, code int) object { return expect(t, post(a, "software", v, id, x), code) }
	if call(object{"action": "status"}, 200)["auto"] != true {
		t.Fatal("checks disabled")
	}
	call(object{"action": "auto", "auto": false}, 200)
	cfg, err := newApp(a.dir, a.actual, false)
	if err != nil || !cfg.cfg.DisableUpdateChecks {
		t.Fatal("setting not saved")
	}
	var major, minor, patch int
	if _, err := fmt.Sscanf(version, "%d.%d.%d", &major, &minor, &patch); err != nil {
		t.Fatal(err)
	}
	next := fmt.Sprintf("%d.%d.%d", major, minor, patch+1)
	a.software.info.Latest = next
	a.software.info.Available = true
	n := 0
	a.software.request = func(tag string) error { n++; return nil }
	call(object{"action": "install", "version": next}, 400)
	call(object{"action": "install", "version": version, "confirm": true}, 400)
	if n != 0 {
		t.Fatal("unexpected install")
	}
	for _, code := range []int{200, 409} {
		call(object{"action": "install", "version": next, "confirm": true}, code)
	}
	if n != 1 {
		t.Fatal("duplicate install")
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
