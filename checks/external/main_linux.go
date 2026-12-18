package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/miekg/dns"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type obj = map[string]any

var token string
var web = http.Client{Timeout: 30 * time.Second}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func post(op string, data obj, code int) obj {
	if data == nil {
		data = obj{}
	}
	b, e := json.Marshal(data)
	must(e)
	r, e := http.NewRequest("POST", "http://127.0.0.1:8088/api/"+op, bytes.NewReader(b))
	must(e)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-CSRF", token)
	res, e := web.Do(r)
	must(e)
	defer res.Body.Close()
	if res.StatusCode != code {
		panic(fmt.Sprint(op, res.StatusCode))
	}
	var out obj
	must(json.NewDecoder(res.Body).Decode(&out))
	return out
}
func dnsCheck(n, a, aaaa string) {
	for _, proto := range []string{"tcp", "udp"} {
		for kind, want := range map[uint16]string{dns.TypeA: a, dns.TypeAAAA: aaaa} {
			c := dns.Client{Net: proto, Timeout: 2 * time.Second}
			m, _, e := c.Exchange(new(dns.Msg).SetQuestion(dns.Fqdn(n), kind), "127.0.0.1:5354")
			must(e)
			if m.Rcode != 0 || len(m.Answer) < 1 {
				panic(m.String())
			}
			var got string
			switch v := m.Answer[0].(type) {
			case *dns.A:
				got = v.A.String()
			case *dns.AAAA:
				got = v.AAAA.String()
			}
			if got != want {
				panic(m.String())
			}
		}
	}
	fmt.Println("PASS TCP+UDP A+AAAA", n, a, aaaa)
}
func main() {
	if len(os.Args) != 2 || os.Args[1] != "--disposable-only" {
		panic("requires disposable VM")
	}
	devices, e := os.ReadDir("/sys/class/net")
	must(e)
	for _, dev := range devices {
		if _, e := os.Stat("/sys/class/net/" + dev.Name() + "/device"); !os.IsNotExist(e) {
			panic("NIC present")
		}
	}
	const dir = "/tmp/private-external"
	must(os.Mkdir(dir, 0700))
	must(os.Chown(dir, 65534, 65534))
	web.Jar, e = cookiejar.New(nil)
	must(e)
	for i := 0; i < 2; i++ {
		cmd := exec.Command("/tmp/adshield", "-service", "-mode", "external", "-data", dir, "-web", "127.0.0.1:8088", "-dns", "127.0.0.1:5354", "-upstream", "127.0.0.1:53")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: 65534, Gid: 65534}}
		must(cmd.Start())
		fmt.Println("started as uid=65534 gid=65534", cmd.Args)
		for j := 0; j < 150; j++ {
			h, e := web.Get("http://127.0.0.1:8088/")
			if e == nil {
				h.Body.Close()
				if h.StatusCode == 200 {
					break
				}
			}
			time.Sleep(200 * time.Millisecond)
		}
		post("system", nil, 401)
		token = post("login", obj{"username": "root", "password": "password"}, 200)["csrf"].(string)
		s := post("system", nil, 200)
		if s["mode"] != "external" || s["dnsAddr"] != "127.0.0.1:5354" || s["upstream"] != "127.0.0.1:53" || s["dns"] != true {
			panic("wrong mode or DNS settings")
		}
		fmt.Println("PASS authenticated and validated mode=external DNS 127.0.0.1:5354 upstream 127.0.0.1:53")
		dnsCheck("localhost", "127.0.0.1", "::1")
		if i == 0 {
			post("rule", obj{"kind": "black", "action": "add", "domains": []string{"ads.example.org"}, "enabled": true}, 200)
		}
		dnsCheck("ads.example.org", "0.0.0.0", "::")
		post("logout", nil, 200)
		post("session", nil, 401)
		must(cmd.Process.Signal(syscall.SIGTERM))
		must(cmd.Wait())
		fmt.Println("PASS logout and graceful stop", i+1)
	}
	fmt.Println("PASS manual relaunch and rule persistence")
}
