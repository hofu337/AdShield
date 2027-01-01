package upstream

import (
	"adshield/internal/doq"
	"bytes"
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
)

func TestDoQStrictFraming(t *testing.T) {
	m := new(dns.Msg).SetQuestion("a.example.", dns.TypeA)
	m.Id = 0
	var b bytes.Buffer
	if err := doq.Write(&b, m); err != nil {
		t.Fatal(err)
	}
	wire := b.Bytes()
	if _, err := doq.Read(bytes.NewReader(wire)); err != nil {
		t.Fatal(err)
	}
	for _, w := range [][]byte{wire[:1], wire[:10], append(wire, 0), append([]byte{wire[0], wire[1], 1}, wire[3:]...)} {
		if _, err := doq.Read(bytes.NewReader(w)); err == nil {
			t.Fatal("invalid frame accepted")
		}
	}
}
func TestDoQReuse(t *testing.T) {
	cfg, roots := testCertificate(t)
	cfg.NextProtos = []string{doq.Protocol}
	l, err := quic.ListenAddr("127.0.0.1:0", cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		c, err := l.Accept(ctx)
		if err != nil {
			done <- err
			return
		}
		for range 2 {
			s, err := c.AcceptStream(ctx)
			if err != nil {
				done <- err
				return
			}
			q, err := doq.Read(s)
			if err != nil {
				done <- err
				return
			}
			if err = doq.Write(s, new(dns.Msg).SetReply(q)); err != nil {
				done <- err
				return
			}
			if err = s.Close(); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	p, err := New(fmt.Sprintf("quic://resolver.test:%d#127.0.0.1", l.Addr().(*net.UDPAddr).Port), permitTestAddr)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	p.peers[0].tls.RootCAs = roots
	for range 2 {
		query := new(dns.Msg).SetQuestion("a.example.", dns.TypeA)
		r, code := p.Exchange(ctx, query, false)
		if code != "" || r == nil || r.Id != query.Id {
			t.Fatal(code, r)
		}
	}
	if err = <-done; err != nil {
		t.Fatal(err)
	}
}
