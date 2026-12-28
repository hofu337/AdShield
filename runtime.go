package main

import (
	"adshield/engine"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/miekg/dns"
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

const version = "0.2.0"

var bad = errors.New("invalid")
var conflict = errors.New("conflict")

func secret(n int) string      { return hex.EncodeToString(randomBytes(n)) }
func randomBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func atomicWrite(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".adshield-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	d, err := os.Open(filepath.Dir(path))
	if err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
func exists(file string) bool { _, err := os.Stat(file); return err == nil }
func same(x, y string) bool   { return x != "" && subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1 }

// Restrict positive evidence to an address RR for the exact question.
// No unrelated Additional/Answer record or empty NOERROR is accepted.
func diagnosticAddress(m *dns.Msg, zero bool) bool {
	if m == nil || len(m.Question) != 1 || !m.Response || m.Truncated || m.Rcode != dns.RcodeSuccess || len(m.Answer) == 0 {
		return false
	}
	q := m.Question[0]
	match := false
	for _, rr := range m.Answer {
		h := rr.Header()
		if !strings.EqualFold(h.Name, q.Name) || h.Class != dns.ClassINET || h.Rrtype != q.Qtype {
			continue
		}
		var ip net.IP
		switch r := rr.(type) {
		case *dns.A:
			if q.Qtype == dns.TypeA {
				ip = r.A
			}
		case *dns.AAAA:
			if q.Qtype == dns.TypeAAAA {
				ip = r.AAAA
			}
		}
		if ip == nil || ip.IsUnspecified() != zero {
			return false
		}
		match = true
	}
	return match
}

// Signal handlers run in the serving loop, away from DNS workers.
func dnsSignal(sig os.Signal, e *engine.Engine, dir string) bool {
	switch sig {
	case syscall.SIGHUP:
		a, b, err := e.ReloadLocalRules(dir)
		if err != nil {
			log.Printf("规则重载失败，保留上次规则：%v", err)
		} else {
			log.Printf("本地规则已重载，白名单 %d，黑名单 %d", a, b)
		}
	case syscall.SIGUSR1:
		stats, _ := json.Marshal(e.DNSStats())
		log.Printf("DNS %s", stats)
	default:
		return false
	}
	return true
}
