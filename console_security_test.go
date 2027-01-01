package main

import (
	"bytes"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

func TestHeaderAndAudit(t *testing.T) {
	a := fixture(t)
	id, csrf := direct(t, a)
	missing := func(r *http.Request) { r.Header.Del("X-Requested-With") }
	wrong := func(r *http.Request) { r.Header.Set("X-Requested-With", "unknown") }
	duplicate := func(r *http.Request) { r.Header.Add("X-Requested-With", "XMLHttpRequest") }
	for _, op := range []string{"resolver", "protocols", "dhcp", "telemetry", "protection", "rule", "reload", "settings", "logout", "password", "bypass", "software", "diagnostics", "clearLogs", "subscription", "restart", "restore", "rollback", "pause"} {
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
func TestConsoleReloadAndDiagnostics(t *testing.T) {
	a := fixture(t)
	root := t.TempDir()
	a.dir = filepath.Join(root, "state")
	id, csrf := direct(t, a)
	save := func(file, content string) {
		if err := atomicWrite(filepath.Join(root, file), []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	save("adshield.conf", "listen=loopback\nconsole=loopback\nupstream=\n")
	save("allow.txt", "public.test\n")
	save("block.txt", "secret.test\n")
	expect(t, post(a, "reload", object{}, id, csrf), 400)
	expect(t, post(a, "reload", object{"confirm": true}, id, csrf), 200)
	if a.cfg.Settings.Upstream != "" {
		t.Fatal("reload not applied")
	}
	save("block.txt", "")
	save("adshield.conf", "listen=loopback\nconsole=loopback\nupstream=192.0.2.40\n")
	expect(t, post(a, "reload", object{"confirm": true}, id, csrf), 400)
	if a.cfg.Settings.Upstream != "" {
		t.Fatal("partial reload")
	}
	a.e.Log("dns", "192.168.2.55 secret.test secret-auth-key")
	expect(t, post(a, "diagnostics", object{}, id, ""), 403)
	report := expect(t, post(a, "diagnostics", object{}, id, csrf), 200)
	if report["version"] != version || report["requests"] != float64(0) || report["upstreamConfigured"] != false {
		t.Fatal("inaccurate report")
	}
	for _, secret := range []string{csrf, id, "192.168.2.55", "secret.test", "secret-auth-key", a.actual.Web, a.actual.DNS, "public.test"} {
		if bytes.Contains(enc(report), []byte(secret)) {
			t.Fatal("private data leaked")
		}
	}
}
func TestConsolePausePresets(t *testing.T) {
	a := fixture(t)
	cookie, csrf := direct(t, a)
	for _, m := range []int{5, 30, 60, 0} {
		start := time.Now().Unix()
		expect(t, post(a, "pause", object{"seconds": m * 60}, cookie, csrf), 200)
		p := expect(t, post(a, "stats", object{}, cookie, csrf), 200)["pauses"].(object)
		if m == 0 {
			if len(p) != 0 {
				t.Fatal("pause did not clear")
			}
			continue
		}
		duration := int64(p["all"].(float64)) - start
		if duration < int64(m*60) || duration > int64(m*60)+1 {
			t.Fatal("wrong pause duration")
		}
	}
}

func TestConsoleBypassIntegration(t *testing.T) {
	a := fixture(t)
	id, csrf := direct(t, a)
	set := object{"action": "set", "ips": []string{"192.168.1.10"}, "macs": []string{"02-01-02-03-04-05"}}
	expect(t, post(a, "bypass", set, id, csrf), 200)
	for _, bad := range []object{
		{"action": "set", "ips": []string{}, "macs": nil},
		{"action": "set", "ips": []string{"8.8.8.8"}, "macs": []string{}},
		{"action": "set", "extra": string(bytes.Repeat([]byte{'a'}, 32768)), "ips": []string{}, "macs": []string{}},
	} {
		expect(t, post(a, "bypass", bad, id, csrf), 400)
	}
	got := expect(t, post(a, "bypass", object{"action": "list"}, id, csrf), 200)
	if got["ips"].([]any)[0] != "192.168.1.10" || got["macs"].([]any)[0] != "02:01:02:03:04:05" {
		t.Fatal("bypass not retained")
	}
}
