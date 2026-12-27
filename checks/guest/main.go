// Command guest exercises an installed AdShield in a disposable OpenWrt VM.
// Requires root, a fresh configuration and QEMU -nic none. This is not a
// production diagnostics command. The optional /tmp/awa.txt fixture is a
// pinned copy of the original AWAvenue DNS rules downloaded for this run.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/miekg/dns"
)

const (
	hgzDigest   = "34e4a24064d13b23018dacfd16de3c042fc4a9bf576b0c6519ac69061b80d752"
	awaDigest   = "a49cc55c3f4e446b0cbb486914c231317261b93be3d8f1b38bb45d3a85f3ee5c"
	upstream    = "127.0.0.1:53"
	filter      = "127.0.0.1:5354"
	legitimate  = "accounts.google.com"
	advertising = "ad.doubleclick.net"
	exact       = "exact.guest.test"
)

type obj = map[string]any

var endpoint = flag.String("web", "127.0.0.1:8088", "loopback management address in VM")
var confirmed = flag.Bool("confirm-isolated", false, "allow this test to change a fresh, disposable OpenWrt VM only")
var token string
var web = http.Client{Timeout: 45 * time.Second, Transport: &http.Transport{}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func check(ok bool, f string, v ...any) {
	if !ok {
		panic(fmt.Sprintf(f, v...))
	}
}
func must(e error) {
	if e != nil {
		panic(e.Error())
	}
}
func api(op string, args obj, status int) obj {
	if args == nil {
		args = obj{}
	}
	b, err := json.Marshal(args)
	must(err)
	req, err := http.NewRequest("POST", "http://"+*endpoint+"/api/"+op, bytes.NewReader(b))
	must(err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-CSRF", token)
	resp, err := web.Do(req)
	must(err)
	defer resp.Body.Close()
	check(resp.StatusCode == status, "%s HTTP %d expected %d", op, resp.StatusCode, status)
	var out obj
	must(json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out))
	return out
}
func get(op string) obj { return api(op, nil, 200) }
func pidOf(name string) int {
	paths, _ := filepath.Glob("/proc/[0-9]*/comm")
	var pid int
	for _, p := range paths {
		b, _ := os.ReadFile(p)
		if strings.TrimSpace(string(b)) == name {
			cmd, _ := os.ReadFile(filepath.Join(filepath.Dir(p), "cmdline"))
			argv, args, _ := strings.Cut(string(cmd), "\x00")
			if filepath.Base(argv) != name {
				continue
			}
			// The root DNS guard shares the binary but has its own procd
			// instance. Only the unprivileged service is measured here.
			if name == "adshield" && args == "-dns-guard\x00" {
				continue
			}
			check(pid == 0, "multiple %s processes", name)
			pid, _ = strconv.Atoi(filepath.Base(filepath.Dir(p)))
		}
	}
	check(pid > 1, "missing %s service", name)
	return pid
}
func mem(pid int, phase string) {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	must(err)
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "VmRSS:") || strings.HasPrefix(line, "VmHWM:") || strings.HasPrefix(line, "Uid:") {
			fmt.Println("PROCESS", phase, strings.Join(strings.Fields(line), " "))
			if strings.HasPrefix(line, "Uid:") {
				check(strings.Fields(line)[2] != "0", "service is root")
			}
		}
	}
}
func answer(addr, name, network string, kind uint16) (string, error) {
	q := new(dns.Msg).SetQuestion(dns.Fqdn(name), kind)
	c := &dns.Client{Net: network, Timeout: 3 * time.Second}
	reply, _, err := c.Exchange(q, addr)
	if err != nil {
		return "", err
	}
	if reply.Rcode != dns.RcodeSuccess || reply.Truncated || len(reply.Question) != 1 || reply.Question[0] != q.Question[0] {
		return "", fmt.Errorf("DNS error code=%d", reply.Rcode)
	}
	for _, rr := range reply.Answer {
		switch r := rr.(type) {
		case *dns.A:
			if kind == dns.TypeA {
				return r.A.String(), nil
			}
		case *dns.AAAA:
			if kind == dns.TypeAAAA {
				return r.AAAA.String(), nil
			}
		}
	}
	return "", fmt.Errorf("no address in DNS response")
}
func expect(addr, name, network string, kind uint16, want string) {
	v, e := answer(addr, name, network, kind)
	check(e == nil && v == want, "%s %s %s %s got %q err=%v expected %s", addr, name, network, dns.TypeToString[kind], v, e, want)
}
func all(addr, name, a, aaaa string) {
	for _, network := range []string{"udp", "tcp"} {
		expect(addr, name, network, dns.TypeA, a)
		expect(addr, name, network, dns.TypeAAAA, aaaa)
	}
}
func zone(name string, denied bool) {
	if denied {
		all(filter, name, "0.0.0.0", "::")
	} else {
		all(filter, name, "192.0.2.11", "2001:db8::11")
	}
}
func benchmark(name, expected string) {
	var times []int64
	start := time.Now()
	for i := 0; i < 100; i++ {
		t := time.Now()
		expect(filter, name, "udp", dns.TypeA, expected)
		times = append(times, time.Since(t).Microseconds())
	}
	took := time.Since(start)
	slices.Sort(times)
	fmt.Printf("SERIAL UDP A %s n=100 p50_us=%d p95_us=%d queries/s=%.1f (guest clock, client socket per query)\n", name, times[49], times[94], 100/took.Seconds())
}
func fixture(dnsPID int) func() {
	f, err := os.CreateTemp("/tmp/hosts", "adshield-check-")
	must(err)
	clean := func() { _ = os.Remove(f.Name()); _ = syscall.Kill(dnsPID, syscall.SIGHUP) }
	names := strings.Join([]string{"example.com", legitimate, advertising, "ad4.sina.com.cn", "adserver1.backbeatmedia.com", "adreq.vivo.com.cn", "passport.baidu.com", exact, "child." + exact, "shared.guest.test"}, " ")
	_, err = fmt.Fprintf(f, "192.0.2.11 %s\n2001:db8::11 %s\n", names, names)
	if err == nil {
		err = f.Chmod(0644)
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = syscall.Kill(dnsPID, syscall.SIGHUP)
	}
	if err != nil {
		clean()
		must(err)
	}
	return clean
}
func rule(kind, action string) {
	api("rule", obj{"kind": kind, "action": action, "domains": []string{exact}, "enabled": true}, 200)
}
func hasRule(kind, name, source string) bool {
	r := api("rules", obj{"kind": kind, "search": name}, 200)
	items, _ := r["items"].([]any)
	for _, x := range items {
		m := x.(obj)
		if m["domain"] == name && m["source"] == source && m["enabled"] == true && m["subdomains"] == false {
			return true
		}
	}
	return false
}
func installFeed(backup obj) func() {
	changed := get("backup")
	feeds := changed["Policy"].(obj)["Feeds"].([]any)
	// An upgraded policy may retain the two legacy sources. Match by ID
	// instead of assigning the AWAvenue fixture to every other source.
	seen := make(map[string]bool)
	paths := []string{}
	cleanup := func() {
		for _, p := range paths {
			os.Remove(p)
		}
	}
	defer func() {
		if e := recover(); e != nil {
			cleanup()
			panic(e)
		}
	}()
	for _, entry := range feeds {
		row := entry.(obj)
		id := row["id"].(string)
		check(!seen[id], "duplicate default subscription: %s", id)
		seen[id] = true
		var name, digest string
		switch id {
		case "awa":
			name, digest = "awa", awaDigest
		case "hagezi":
			name, digest = "hgz", hgzDigest
		case "curated":
			// Do not fetch or fabricate a third snapshot in this NIC-less VM.
			row["enabled"] = false
			continue
		default:
			panic("unexpected default subscription: " + id)
		}
		data, err := os.ReadFile("/tmp/" + name + ".txt")
		if os.IsNotExist(err) && name == "hgz" {
			fmt.Println("SKIP pinned HaGeZi input")
			continue
		}
		must(err)
		check(fmt.Sprintf("%x", sha256.Sum256(data)) == digest, "unverified rule input: %s", name)
		path := "/etc/adshield/dns/feed-" + digest + ".txt"
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		must(err)
		paths = append(paths, path)
		_, err = f.Write(data)
		if e := f.Close(); err == nil {
			err = e
		}
		must(err)
		row["Digest"] = digest
		row["updated"] = time.Now().Unix()
	}
	check(seen["awa"] && seen["hagezi"], "missing pinned subscription")
	api("restore", obj{"backup": changed, "confirm": true}, 200)
	for _, v := range get("subscriptions")["items"].([]any) {
		r := v.(obj)
		if r["id"] == "curated" {
			check(r["enabled"] == false && r["status"] == "disabled", "offline subscription unexpectedly active")
			fmt.Println("PASS curated source excluded from two-file offline fixture")
			continue
		}
		if r["id"] == "hagezi" && len(paths) == 1 {
			continue
		}
		check(r["count"].(float64) > 0 && r["status"] == "ok", "bad cache %v", r["id"])
		fmt.Println("PASS offline pinned feed", r["id"], "unique", r["count"])
	}
	return func() { defer cleanup(); api("restore", obj{"backup": backup, "confirm": true}, 200) }
}

var dnsOnly = flag.Bool("dns-only", false, "verify local listeners and exit")

func run() {
	flag.Parse()
	check(*confirmed, "requires -confirm-isolated and a disposable offline OpenWrt VM")
	_, err := os.Stat("/etc/openwrt_release")
	must(err)
	check(os.Geteuid() == 0, "guest root required")
	addr, err := netip.ParseAddrPort(*endpoint)
	must(err)
	check(addr.Addr().IsLoopback(), "web must be loopback")
	devs, err := os.ReadDir("/sys/class/net")
	must(err)
	for _, d := range devs {
		if _, e := os.Stat(filepath.Join("/sys/class/net", d.Name(), "device")); !os.IsNotExist(e) {
			panic("refusing guest with a network card")
		}
	}
	a, d := pidOf("adshield"), pidOf("dnsmasq")
	mem(a, "start")
	all(upstream, "localhost", "127.0.0.1", "::1")
	all(filter, "localhost", "127.0.0.1", "::1")
	fmt.Println("PASS dnsmasq 53 + filter 5354 localhost A/AAAA UDP/TCP before fixture")
	if *dnsOnly {
		return
	}
	web.Jar, err = cookiejar.New(nil)
	must(err)
	api("system", nil, 401)
	start := time.Now()
	r := api("login", obj{"username": "root", "password": "password"}, 200)
	check(r["username"] == "root", "username")
	api("system", nil, 403)
	token = r["csrf"].(string)
	check(token != "", "missing csrf")
	fmt.Printf("PASS authentication and CSRF in %v\n", time.Since(start))
	s := get("system")
	check(s["dnsAddr"] == filter && s["upstream"] == upstream && s["dns"] == true && s["ai"] == "off" && s["mode"] == "dnsmasq", "non-default service")
	check(get("stats")["observe"].(obj)["auto"] == true, "expected default auto observation")
	defer fixture(d)()
	for i := 0; i < 30; i++ {
		ip, _ := answer(upstream, exact, "udp", dns.TypeA)
		if ip == "192.0.2.11" {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	all(upstream, exact, "192.0.2.11", "2001:db8::11")
	all(upstream, advertising, "192.0.2.11", "2001:db8::11")
	fmt.Println("PASS temporary guest-only dnsmasq .test and pinned-name fixtures")
	diag := get("diagnose")
	results := diag["results"].([]any)
	check(len(results) == 2, "missing probe")
	for _, x := range results {
		y := x.(obj)
		check(y["success"] == float64(100) && y["loss"] == float64(0), "diagnostic failure for %s", y["server"])
	}
	fmt.Println("PASS DNS diagnostics against guest dnsmasq fixtures", results, "issues", diag["issues"])
	backup := get("backup")
	check(backup["PasswordHash"] == nil && backup["BrowserToken"] == nil && backup["Models"] == nil, "backup includes secrets")
	fresh := backup["Policy"].(obj)
	check(len(fresh["Black"].(obj)) == 0 && len(fresh["White"].(obj)) == 0, "not a fresh policy")
	if _, err := os.Stat("/tmp/awa.txt"); err == nil {
		defer installFeed(backup)()
		zone(advertising, true)
		if _, err := os.Stat("/tmp/hgz.txt"); err == nil {
			for _, n := range []string{"ad4.sina.com.cn", "adserver1.backbeatmedia.com", "adreq.vivo.com.cn"} {
				zone(n, true)
			}
			zone("passport.baidu.com", false)
		}
	} else {
		fmt.Println("SKIP auto-blacklist: no pinned /tmp/awa.txt fixture")
		defer api("restore", obj{"backup": backup, "confirm": true}, 200)
	}
	zone(legitimate, false)
	zone("shared.guest.test", false)
	_, feedErr := os.Stat("/tmp/awa.txt")
	for i := 0; i < 50; i++ {
		if hasRule("white", legitimate, "protected") && (feedErr != nil || hasRule("black", advertising, "subscription")) {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	check(hasRule("white", legitimate, "protected"), "missing automatic allow rule")
	if feedErr == nil {
		check(hasRule("black", advertising, "subscription"), "missing automatic block rule")
		if _, err := os.Stat("/tmp/hgz.txt"); err == nil {
			for _, n := range []string{"ad4.sina.com.cn", "adserver1.backbeatmedia.com", "adreq.vivo.com.cn"} {
				for i := 0; i < 50 && !hasRule("black", n, "subscription"); i++ {
					time.Sleep(100 * time.Millisecond)
				}
				check(hasRule("black", n, "subscription"), "missing exact auto blacklist %s", n)
			}
			check(hasRule("white", "passport.baidu.com", "protected"), "missing domestic allow")
			count := get("subscriptions")["uniqueDomains"].(float64)
			check(count >= 91493 && count < 91493+977, "union size")
			check(get("stats")["black"] == float64(4), "unexpected duplicates")
			fmt.Println("PASS unified blacklist CN + international + overlap, protected login, unique subscription domains", count)
		}
		fmt.Println("PASS pinned AWAvenue feed imported offline, ad.doubleclick.net sinkhole + automatic blacklist")
	}
	check(!hasRule("white", "shared.guest.test", "protected"), "unexpected automatic allow")
	fmt.Println("PASS automatic allow of accounts.google.com, unknown not auto-allowed, no AI")
	zone(exact, false)
	rule("black", "add")
	zone(exact, true)
	zone("child."+exact, false)
	rule("white", "add")
	zone(exact, false)
	rule("white", "delete")
	zone(exact, true)
	api("pause", obj{"seconds": 120}, 200)
	zone(exact, false)
	api("pause", obj{"seconds": 0}, 200)
	zone(exact, true)
	fmt.Println("PASS blacklist, exact-only, whitelist priority, removal, pause and resume via UDP/TCP A/AAAA")
	mem(a, "rules")
	benchmark(exact, "0.0.0.0")
	benchmark("child."+exact, "192.0.2.11")
	mem(a, "loaded")
	old := s["refresh"]
	s["refresh"] = 13
	api("settings", s, 400)
	s["confirm"] = true
	api("settings", s, 200)
	check(get("system")["refresh"] == float64(13), "settings not applied")
	rule("black", "delete")
	zone(exact, false)
	api("rollback", obj{"confirm": true}, 200)
	check(get("system")["refresh"] == old, "rollback failed")
	zone(exact, true)
	fmt.Println("PASS rejected unconfirmed change, live settings and policy rollback")
	mem(a, "rollback")
	s["dnsAddr"] = "127.0.0.1:53"
	s["upstream"] = "127.0.0.1:5454"
	api("settings", s, 409)
	check(get("system")["dnsAddr"] == filter, "port 53 collision")
	all(upstream, "localhost", "127.0.0.1", "::1")
	fmt.Println("PASS occupied DNS port rejected and original resolver healthy")
}
func main() {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println("FAIL", e)
			os.Exit(1)
		}
	}()
	run()
	if *dnsOnly {
		return
	}
	check(get("stats")["black"] == float64(0) && get("stats")["white"] == float64(0), "backup not restored")
	get("logout")
	api("session", nil, 401)
	all(filter, "localhost", "127.0.0.1", "::1")
	fmt.Println("PASS original policy restored, session expired, localhost resolves after cleanup")
	fmt.Println("ADSHIELD_GUEST_OK")
}
