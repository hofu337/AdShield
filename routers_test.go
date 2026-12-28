//go:build !dnscore

package main

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRouterHost(t *testing.T) {
	for src, out := range map[string]string{" 192.168.1.1 ": "192.168.1.1", "[fd12::a]": "fd12::a", "Router.LAN.": "router.lan", "fe80::1%br-lan": "fe80::1%br-lan", "MiWiFi": "miwifi"} {
		if routerHost(src) != out {
			t.Fatalf("host %s", src)
		}
	}
	for _, src := range []string{"127.0.0.1", "8.8.8.8", "http://router.lan", "10.0.0.1:80", "192.168.1.1/24", "::1", "::", "0.0.0.0", "::ffff:192.168.1.1", "user@host", "router..lan", "router.lan/a", "localhost", "fe80::1%eth0;id", strings.Repeat("a", 64) + ".lan"} {
		if routerHost(src) != "" {
			t.Fatal(src)
		}
	}
	if managementIP(netip.MustParseAddr("224.0.0.1")) {
		t.Fatal("multicast")
	}
}
func TestManagedRouters(t *testing.T) {
	a := fixture(t)
	expect(t, post(a, "routers", object{"action": "list"}, "", ""), 401)
	cookie, csrf := login(t, a, "password")
	call := func(row object, status int) object { return expect(t, post(a, "routers", row, cookie, csrf), status) }
	expect(t, post(a, "routers", object{"action": "add"}, cookie, ""), 403)
	add := func(name, host string, code int) { call(object{"action": "add", "name": name, "host": host}, code) }
	add("IPv4", "10.1.0.1", 200)
	add("IPv6", "[fd00::22]", 200)
	add("Host", "ROUTER.LAN.", 200)
	add("dup", "router.lan", 409)
	add("bad", "https://host", 400)
	if len(a.cfg.Routers) != 3 {
		t.Fatal("unexpected inventory")
	}
	op := func(i int, action string, confirm bool, code int) {
		r := a.cfg.Routers[i]
		call(object{"action": action, "id": r.ID, "revision": r.Revision, "name": "new", "host": "192.168.7.2", "confirm": confirm}, code)
	}
	op(0, "lock", true, 400)
	stale := a.cfg.Routers[0]
	op(0, "bind", false, 200)
	op(1, "bind", false, 200)
	if a.cfg.Routers[1].Bound != "fd00::22" {
		t.Fatal("IPv6 binding")
	}
	call(object{"action": "remove", "id": stale.ID, "revision": stale.Revision, "confirm": true}, 409)
	op(0, "lock", false, 200)
	op(0, "edit", true, 409)
	op(0, "remove", true, 409)
	op(0, "unlock", false, 400)
	path := filepath.Join(a.dir, "admin.json")
	before, _ := os.ReadFile(path)
	rows := call(object{"action": "list"}, 200)["routers"].([]any)
	if len(rows) != 3 || rows[0].(map[string]any)["filtered"] != float64(0) {
		t.Fatal("invented activity")
	}
	again, err := newApp(a.dir, a.actual, false)
	if err != nil || !again.cfg.Routers[0].Locked {
		t.Fatal("restart", err)
	}
	saved, _ := os.ReadFile(path)
	if string(before) != string(saved) {
		t.Fatal("read modified state")
	}
	op(0, "unlock", true, 200)
	op(0, "edit", true, 200)
	if a.cfg.Routers[0].Bound != "" {
		t.Fatal("stale binding")
	}
	op(0, "remove", false, 400)
	op(0, "remove", true, 200)
	if len(a.cfg.Routers) != 2 {
		t.Fatal("wrong record removed")
	}
}
