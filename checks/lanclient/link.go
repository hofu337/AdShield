package main

import (
	"fmt"
	"github.com/miekg/dns"
	"net"
	"time"
)

func linkQuery(endpoint, domain string, kind uint16, want string) {
	linkFrom(endpoint, domain, kind, want, "")
}

func linkFrom(endpoint, domain string, kind uint16, want, source string) {
	for _, proto := range []string{"udp", "tcp"} {
		q := new(dns.Msg).SetQuestion(domain+".", kind)
		c := dns.Client{Net: proto, Timeout: 4 * time.Second}
		if source != "" {
			ip := net.ParseIP(source)
			var addr net.Addr = &net.UDPAddr{IP: ip}
			if proto == "tcp" {
				addr = &net.TCPAddr{IP: ip}
			}
			c.Dialer = &net.Dialer{LocalAddr: addr, Timeout: 4 * time.Second}
		}
		m, _, err := c.Exchange(q, endpoint)
		must(err == nil, err)
		must(m.Rcode == 0 && len(m.Answer) == 1, proto, m)
		ip := ""
		switch x := m.Answer[0].(type) {
		case *dns.A:
			ip = x.A.String()
		case *dns.AAAA:
			ip = x.AAAA.String()
		}
		must(ip == want, proto, " expected ", want, " got ", ip)
		fmt.Println("PASS", proto, endpoint, domain, ip)
	}
}

func linkTest(phase string) {
	const addr = "192.168.1.1:53"
	const v6 = "[fd42:5::1]:53"
	const ok4 = "93.184.216.34"
	const ok6 = "2606:2800:220:1::1"
	const expected = `{"action":"check"}`
	switch phase {
	case "linkBefore":
		post("rule", `{"kind":"black","action":"add","domains":["ads.example.org","white.example.org"],"enabled":true}`)
		post("rule", `{"kind":"white","action":"add","domains":["white.example.org"],"enabled":true}`)
		linkQuery(addr, "ads.example.org", dns.TypeA, ok4)
		s := post("stats", "{}")
		fmt.Println("BASE", s["requests"], s["total"])
		must(s["total"] == float64(0), "unexpected block")
	case "linkApply":
		s := post("dnsLink", expected)
		fmt.Println("CHECK", s["state"], s["targets"], s["upstream"])
		must(s["state"] == "ready", s["state"])
		n := post("stats", "{}")
		v := post("dnsLink", fmt.Sprintf(`{"action":"apply","confirm":true,"token":"%s"}`, s["token"]))
		fmt.Println("APPLY", v["state"], v["verified"])
		must(v["verified"] == true && v["active"] == true && len(v["targets"].([]any)) == 2, "failed apply")
		linkQuery(addr, "ads.example.org", dns.TypeA, "0.0.0.0")
		linkQuery(v6, "ads.example.org", dns.TypeAAAA, "::")
		linkQuery(addr, "white.example.org", dns.TypeA, ok4)
		linkQuery(v6, "white.example.org", dns.TypeAAAA, ok6)
		linkQuery(addr, "normal.example.org", dns.TypeAAAA, ok6)
		linkQuery(v6, "normal.example.org", dns.TypeA, ok4)
		time.Sleep(300 * time.Millisecond)
		m := post("stats", "{}")
		fmt.Println("DELTA requests", m["requests"].(float64)-n["requests"].(float64), "blocked", m["total"].(float64)-n["total"].(float64))
		must(m["requests"].(float64) >= n["requests"].(float64)+6 && m["total"].(float64) >= n["total"].(float64)+2 && m["lastLocalBlock"].(float64) > 0, "missing statistics")
	case "linkUndo":
		s := post("dnsLink", expected)
		must(s["verified"] == true, "lost link")
		v := post("dnsLink", fmt.Sprintf(`{"action":"undo","confirm":true,"token":"%s"}`, s["token"]))
		must(v["state"] == "restored", v["state"])
		linkQuery(addr, "ads.example.org", dns.TypeA, ok4)
		linkQuery(v6, "ads.example.org", dns.TypeAAAA, ok6)
	case "linkProxy":
		s := post("dnsLink", expected)
		must(s["state"] == "custom", s["state"])
	default:
		panic("invalid phase")
	}
}

// The second guest also owns .23, an unselected source on the same link.
func coreTest(phase string) {
	const router4, router6 = "192.168.1.1:53", "[fd42:5::1]:53"
	const ok4, ok6 = "93.184.216.34", "2606:2800:220:1::1"
	if phase == "coreTrial" {
		linkFrom(router4, "trial.ads.example.com", dns.TypeA, "0.0.0.0", "192.168.1.22")
		linkFrom("192.0.2.53:53", "fixed.ads.example.com", dns.TypeA, "0.0.0.0", "192.168.1.22")
		linkFrom(router4, "direct.ads.example.com", dns.TypeA, ok4, "192.168.1.23")
		return
	}
	v4, v6 := ok4, ok6
	if phase != "coreBefore" && phase != "coreRestored" {
		v4, v6 = "0.0.0.0", "::"
	}
	linkQuery(router4, phase+".ads.example.com", dns.TypeA, v4)
	linkQuery(router6, phase+".ads.example.com", dns.TypeAAAA, v6)
	linkQuery(router4, phase+".safe.ads.example.com", dns.TypeA, ok4)
	linkQuery(router6, phase+".safe.ads.example.com", dns.TypeAAAA, ok6)
	linkQuery(router4, phase+".normal.example.org", dns.TypeAAAA, ok6)
	linkQuery(router6, phase+".normal.example.org", dns.TypeA, ok4)
}
