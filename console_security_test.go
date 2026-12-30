package main

import (
	"bytes"
	"net/http"
	"testing"
)

func TestHeaderAndAudit(t *testing.T) {
	a := fixture(t)
	id, csrf := direct(t, a)
	missing := func(r *http.Request) { r.Header.Del("X-Requested-With") }
	wrong := func(r *http.Request) { r.Header.Set("X-Requested-With", "unknown") }
	duplicate := func(r *http.Request) { r.Header.Add("X-Requested-With", "XMLHttpRequest") }
	for _, op := range []string{"rule", "reload", "settings", "logout", "password", "bypass", "software", "clientRules", "diagnostics", "clearLogs", "subscription", "restart", "observe", "model", "restore", "rollback", "pause"} {
		for _, mod := range []func(*http.Request){missing, wrong, duplicate} {
			expect(t, post(a, op, object{}, id, csrf, mod), 403)
		}
	}
	expect(t, post(a, "rule", object{}, id, ""), 403)
	expect(t, post(a, "rule", object{"action": "add", "kind": "white", "domains": []string{"redact.test"}}, id, csrf), 200)
	logs := enc(expect(t, post(a, "logs", object{"category": "audit"}, id, csrf, missing), 200))
	for _, raw := range []string{csrf, id, "192.168.2.55", "redact.test"} {
		if bytes.Contains(logs, []byte(raw)) {
			t.Fatal("raw content in audit")
		}
	}
	for _, want := range []string{"rule HTTP 200", "rule HTTP 403"} {
		if !bytes.Contains(logs, []byte(want)) {
			t.Fatalf("missing %s", want)
		}
	}
}
