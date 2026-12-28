// Test client only. Run inside an isolated second VM on a private QEMU link.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"os"
	"time"

	"github.com/miekg/dns"
)

const router = "http://192.168.1.1:8088"

var client = &http.Client{Timeout: 48 * time.Second}
var csrf string

func must(ok bool, args ...any) {
	if !ok {
		panic(fmt.Sprint(args...))
	}
}
func post(method, payload string) map[string]any {
	r, err := http.NewRequest("POST", router+"/api/"+method, bytes.NewBufferString(payload))
	must(err == nil, err)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", router)
	r.Header.Set("X-CSRF", csrf)
	response, err := client.Do(r)
	must(err == nil, err)
	defer response.Body.Close()
	must(response.StatusCode == 200, method, response.StatusCode)
	var obj map[string]any
	must(json.NewDecoder(response.Body).Decode(&obj) == nil, method)
	return obj
}
func query(addr, expected string) {
	for _, network := range []string{"udp", "tcp"} {
		q := new(dns.Msg).SetQuestion("ads.lan.", dns.TypeA)
		c := dns.Client{Net: network, Timeout: 4 * time.Second}
		m, _, err := c.Exchange(q, addr)
		must(err == nil, network, err)
		must(m.Rcode == dns.RcodeSuccess && len(m.Answer) == 1, network, m)
		ip := m.Answer[0].(*dns.A).A.String()
		must(ip == expected, network, " got ", ip, " want ", expected)
		fmt.Println("PASS", network, addr, ip)
	}
}
func main() {
	must(len(os.Args) == 2, "isolated VM test only")
	switch os.Args[1] {
	case "coreBefore", "coreActive", "coreRetained", "coreRestored", "coreTrial", "coreIPv6":
		coreTest(os.Args[1])
		return
	}
	client.Jar, _ = cookiejar.New(nil)
	csrf = post("login", `{"username":"root","password":"password"}`)["csrf"].(string)
	defer post("logout", "{}")
	const addr = "192.168.1.1:53"
	switch os.Args[1] {
	case "before":
		post("rule", `{"kind":"black","action":"add","domains":["ads.lan"],"enabled":true}`)
		query(addr, "192.168.1.55")
		must(post("stats", "{}")["lastClientDNS"] == float64(0), "unexpected client activity")
	case "connected":
		must(post("system", "{}")["lanClient"] == "192.168.1.22", "missing secondary listener")
		query(addr, "0.0.0.0")
		query("192.0.2.53:53", "0.0.0.0")
		s := post("stats", "{}")
		must(s["lastClientDNS"].(float64) > 0 && s["lastClientBlock"].(float64) > 0, "missing counters")
		post("rule", `{"kind":"white","action":"add","domains":["ads.lan"],"enabled":true}`)
		query(addr, "192.168.1.55")
	case "excluded":
		query(addr, "192.168.1.55")
		q := new(dns.Msg).SetQuestion("ads.lan.", dns.TypeA)
		for _, protocol := range []string{"udp", "tcp"} {
			c := dns.Client{Net: protocol, Timeout: 4 * time.Second}
			m, _, err := c.Exchange(q, "192.168.1.1:5354")
			must(err == nil && m.Rcode == dns.RcodeRefused, "secondary source ACL", err)
		}
		must(post("stats", "{}")["lastClientDNS"] == float64(0), "wrong client recorded")
	case "after":
		query(addr, "192.168.1.55")
	default:
		linkTest(os.Args[1])
	}
	fmt.Println("PASS", os.Args[1])
}
