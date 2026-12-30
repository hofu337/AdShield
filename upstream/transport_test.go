package upstream

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miekg/dns"
)

func testCertificate(t *testing.T) (*tls.Config, *x509.CertPool) {
	t.Helper()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"resolver.test"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
	raw, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(raw)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{raw}, PrivateKey: key}}}, pool
}

func answerPipe(server net.Conn, config *tls.Config, doh bool) error {
	defer server.Close()
	if err := server.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	conn := tls.Server(server, config)
	r := bufio.NewReader(conn)
	dot := &dns.Conn{Conn: conn}
	for range 2 {
		if !doh {
			q, err := dot.ReadMsg()
			if err != nil {
				return err
			}
			if err = dot.WriteMsg(new(dns.Msg).SetReply(q)); err != nil {
				return err
			}
			continue
		}
		req, err := http.ReadRequest(r)
		if err != nil {
			return err
		}
		if req.Method != http.MethodPost || req.Host != "resolver.test" || req.URL.Path != "/dns-query" || req.Header.Get("Accept") != dnsMediaType || req.Header.Get("Content-Type") != dnsMediaType {
			return errors.New("invalid DoH request")
		}
		data, err := io.ReadAll(req.Body)
		req.Body.Close()
		if err != nil {
			return err
		}
		q := new(dns.Msg)
		if err = q.Unpack(data); err != nil {
			return err
		}
		out, err := new(dns.Msg).SetReply(q).Pack()
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n", dnsMediaType, len(out)); err != nil {
			return err
		}
		if _, err = conn.Write(out); err != nil {
			return err
		}
	}
	if conn.ConnectionState().ServerName != "resolver.test" {
		return errors.New("unexpected TLS server name")
	}
	return nil
}

func TestEncryptedSessionReuse(t *testing.T) {
	for _, spec := range []string{"tls://resolver.test#1.1.1.1", "https://resolver.test/dns-query#1.1.1.1"} {
		t.Run(spec, func(t *testing.T) {
			cfg, roots := testCertificate(t)
			dst, err := parse(spec)
			if err != nil {
				t.Fatal(err)
			}
			var deny atomic.Bool
			tr := newTransport(dst, func(string) error {
				if deny.Load() {
					return net.ErrClosed
				}
				return nil
			})
			defer tr.close()
			tr.tls.RootCAs = roots
			var dials atomic.Int32
			done := make(chan error, 1)
			tr.dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
				if dials.Add(1) > 1 || network != "tcp" || addr != dst.addr {
					return nil, fmt.Errorf("unexpected dial %s %s", network, addr)
				}
				c, s := net.Pipe()
				go func() { done <- answerPipe(s, cfg, tr.http != nil) }()
				return c, nil
			}
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			for range 2 {
				q := new(dns.Msg).SetQuestion("www.example.", dns.TypeA)
				m, err := tr.exchange(ctx, q, false)
				if err != nil || m == nil || m.Id != q.Id || !m.Response {
					t.Fatal(m, err)
				}
			}
			if err = <-done; err != nil {
				t.Fatal(err)
			}
			deny.Store(true)
			if _, err = tr.exchange(ctx, new(dns.Msg), false); !errors.Is(err, net.ErrClosed) || dials.Load() != 1 {
				t.Fatal(dials.Load(), err)
			}
		})
	}
}
