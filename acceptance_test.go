//go:build !dnscore

package main

import (
	"fmt"
	"github.com/miekg/dns"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestDigAcceptance exercises checks/verify.py over real loopback sockets.
// A fixed .test zone isolates the policy under test from public DNS changes.
func TestDigAcceptance(t *testing.T) {
	if os.Getenv("ADSHIELD_DIG") != "1" {
		t.Skip("opt in with ADSHIELD_DIG=1 on a host with dig and Python 3")
	}
	a := fixture(t)
	ref, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ref.Close()
	pc, err := net.ListenPacket("udp", ref.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	handler := dns.HandlerFunc(func(w dns.ResponseWriter, r *dns.Msg) {
		m := new(dns.Msg).SetReply(r)
		m.Authoritative = true
		q := r.Question[0]
		if !strings.HasSuffix(q.Name, ".probe.test.") {
			m.Rcode = dns.RcodeRefused
		} else {
			typ := "A 192.0.2.42"
			if q.Qtype == dns.TypeAAAA {
				typ = "AAAA 2001:db8::42"
			}
			rr, e := dns.NewRR(fmt.Sprintf("%s 0 IN %s", q.Name, typ))
			if e != nil {
				t.Error(e)
				return
			}
			m.Answer = []dns.RR{rr}
		}
		if e := w.WriteMsg(m); e != nil {
			t.Error(e)
		}
	})
	for _, srv := range []*dns.Server{{Net: "udp", PacketConn: pc, Handler: handler}, {Net: "tcp", Listener: ref, Handler: handler}} {
		up := make(chan struct{})
		srv.NotifyStartedFunc = func() { close(up) }
		go func() {
			if e := srv.ActivateAndServe(); e != nil {
				t.Error(e)
			}
		}()
		<-up
		defer srv.Shutdown()
	}
	a.e.SetUpstream(ref.Addr().String())
	for _, r := range []object{
		{"kind": "black", "domains": []string{"both.probe.test", "exact.probe.test"}},
		{"kind": "black", "domains": []string{"tree.probe.test"}, "subdomains": true},
		{"kind": "white", "domains": []string{"safe.tree.probe.test", "both.probe.test"}},
	} {
		r["action"] = "add"
		r["enabled"] = true
		if _, err := a.e.Action("rule", enc(r)); err != nil {
			t.Fatal(err)
		}
	}
	listener, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	addr := listener.Addr().String()
	listener.Close()
	if err = a.e.Start(addr); err != nil {
		t.Fatal(err)
	}
	_, base, _ := net.SplitHostPort(ref.Addr().String())
	_, port, _ := net.SplitHostPort(addr)
	cmd := exec.Command("python3", "-B", "checks/verify.py", "--reference", "127.0.0.1", "--reference-port", base, "--target", "127.0.0.1", "--target-port", port, "--zone", "probe.test", "--block", "zero")
	cmd.Env = append(os.Environ(), "HOME="+t.TempDir())
	report, e := cmd.CombinedOutput()
	t.Logf("\n%s", report)
	if e != nil {
		t.Fatal(e)
	}
}
