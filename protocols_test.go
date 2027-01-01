package main

import (
	"adshield/internal/doq"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
)

func reserveEndpoint(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	return addr
}
func TestEncryptedInboundAndFailedChange(t *testing.T) {
	a := fixture(t)
	if (&packetReply{remote: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 12345}}).RemoteAddr().Network() != "tcp" {
		t.Fatal("DoQ must use full stream response size")
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), DNSNames: []string{"localhost"}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, template, template, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, _ := x509.MarshalPKCS8PrivateKey(key)
	os.WriteFile(filepath.Join(a.dir, "tls.crt"), pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600)
	os.WriteFile(filepath.Join(a.dir, "tls.key"), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0600)
	roots := x509.NewCertPool()
	cert, _ := x509.ParseCertificate(der)
	roots.AddCert(cert)
	cfg := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12, ServerName: "localhost"}
	endpoints := protocolConfig{HTTPS: reserveEndpoint(t), TLS: reserveEndpoint(t), QUIC: reserveEndpoint(t)}
	if err = a.startProtocols(endpoints); err != nil {
		t.Fatal(err)
	}
	defer a.encrypted.shutdown()
	if _, err = a.e.Action("rule", []byte(`{"action":"add","kind":"black","enabled":true,"domains":["ads.example.org"]}`)); err != nil {
		t.Fatal(err)
	}
	q := new(dns.Msg).SetQuestion("ads.example.org.", dns.TypeA)
	m, _, err := (&dns.Client{Net: "tcp-tls", TLSConfig: cfg, Timeout: 2 * time.Second}).Exchange(q, endpoints.TLS)
	if err != nil || len(m.Answer) != 1 || m.Answer[0].(*dns.A).A.String() != "0.0.0.0" {
		t.Fatal(m, err)
	}
	wire, _ := q.Pack()
	client := &http.Client{Transport: &http.Transport{TLSClientConfig: cfg}, Timeout: 3 * time.Second}
	resp, err := client.Post("https://"+endpoints.HTTPS+"/dns-query", "application/dns-message", bytes.NewReader(wire))
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || new(dns.Msg).Unpack(body) != nil {
		t.Fatal(resp.StatusCode)
	}
	client.CloseIdleConnections()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	quicTLS := cfg.Clone()
	quicTLS.NextProtos = []string{doq.Protocol}
	conn, err := quic.DialAddr(ctx, endpoints.QUIC, quicTLS, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseWithError(0, "done")
	stream, err := conn.OpenStreamSync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	q.Id = 0
	stream.SetDeadline(time.Now().Add(3 * time.Second))
	if err = doq.Write(stream, q); err != nil {
		t.Fatal(err)
	}
	stream.Close()
	m, err = doq.Read(stream)
	if err != nil || len(m.Answer) != 1 {
		t.Fatal(m, err)
	}
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	if err = a.startProtocols(protocolConfig{HTTPS: busy.Addr().String()}); err == nil {
		t.Fatal("conflict ignored")
	}
	if a.encrypted.cfg != endpoints {
		t.Fatal("previous protocols lost")
	}
}
