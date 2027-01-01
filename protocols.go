package main

import (
	"adshield/internal/doq"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"sync"
	"time"

	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
)

var errProtocolCertificate = errors.New("tlsMissing")

type protocolConfig struct {
	HTTPS string `json:"https"`
	TLS   string `json:"tls"`
	QUIC  string `json:"quic"`
}
type protocolSet struct {
	mu    sync.Mutex
	close []func()
	cfg   protocolConfig
}

func (c protocolConfig) valid() bool {
	for _, addr := range []string{c.HTTPS, c.TLS, c.QUIC} {
		if addr != "" {
			if _, ok := address(addr, true); !ok {
				return false
			}
		}
	}
	return c.HTTPS == "" || c.HTTPS != c.TLS
}

type packetReply struct {
	remote  net.Addr
	message *dns.Msg
}

func (w *packetReply) LocalAddr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)} }
func (w *packetReply) RemoteAddr() net.Addr {
	if addr, ok := w.remote.(*net.UDPAddr); ok {
		return &net.TCPAddr{IP: addr.IP, Port: addr.Port, Zone: addr.Zone}
	}
	return w.remote
}
func (w *packetReply) WriteMsg(m *dns.Msg) error { w.message = m.Copy(); return nil }
func (w *packetReply) Write(b []byte) (int, error) {
	m := new(dns.Msg)
	if err := m.Unpack(b); err != nil {
		return 0, err
	}
	w.message = m
	return len(b), nil
}
func (w *packetReply) Close() error        { return nil }
func (w *packetReply) TsigStatus() error   { return nil }
func (w *packetReply) TsigTimersOnly(bool) {}
func (w *packetReply) Hijack()             {}
func (a *app) doh(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/dns-query" {
		http.NotFound(w, r)
		return
	}
	remote, err := net.ResolveTCPAddr("tcp", r.RemoteAddr)
	if err != nil || !localAddr(remote.IP) {
		http.Error(w, "forbidden", 403)
		return
	}
	var body []byte
	switch r.Method {
	case "GET":
		body, err = base64.RawURLEncoding.DecodeString(r.URL.Query().Get("dns"))
	case "POST":
		if r.Header.Get("Content-Type") != "application/dns-message" {
			http.Error(w, "content type", 415)
			return
		}
		body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, 65535))
	default:
		w.WriteHeader(405)
		return
	}
	query := new(dns.Msg)
	if err != nil || query.Unpack(body) != nil {
		http.Error(w, "invalid DNS message", 400)
		return
	}
	reply := &packetReply{remote: remote}
	a.e.ServeDNS(reply, query)
	if reply.message == nil {
		http.Error(w, "DNS failed", 502)
		return
	}
	data, err := reply.message.Pack()
	if err != nil {
		http.Error(w, "DNS failed", 502)
		return
	}
	w.Header().Set("Content-Type", "application/dns-message")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(data)
}
func localAddr(ip net.IP) bool { return ip.IsLoopback() || ip.IsPrivate() }
func (s *protocolSet) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeLocked()
}
func (s *protocolSet) closeLocked() {
	for _, close := range s.close {
		close()
	}
	s.close = nil
}
func (a *app) startProtocols(c protocolConfig) error {
	if !c.valid() {
		return bad
	}
	var certificate tls.Certificate
	var err error
	if c.HTTPS != "" || c.TLS != "" || c.QUIC != "" {
		certificate, err = tls.LoadX509KeyPair(filepath.Join(a.dir, "tls.crt"), filepath.Join(a.dir, "tls.key"))
		if err != nil {
			return errProtocolCertificate
		}
	}
	s := &a.encrypted
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.cfg
	s.closeLocked()
	if err = a.bindProtocols(c, certificate); err != nil {
		s.closeLocked()
		_ = a.bindProtocols(old, certificate)
		return err
	}
	s.cfg = c
	return nil
}
func (a *app) bindProtocols(c protocolConfig, cert tls.Certificate) error {
	cfg := &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}
	if c.HTTPS != "" {
		listener, err := tls.Listen("tcp", c.HTTPS, cfg)
		if err != nil {
			return err
		}
		server := &http.Server{Handler: http.HandlerFunc(a.doh), ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8192}
		a.encrypted.close = append(a.encrypted.close, func() { _ = server.Close(); _ = listener.Close() })
		go server.Serve(listener)
	}
	if c.TLS != "" {
		listener, err := tls.Listen("tcp", c.TLS, cfg)
		if err != nil {
			return err
		}
		server := &dns.Server{Listener: listener, Net: "tcp-tls", Handler: a.e, ReadTimeout: 4 * time.Second, WriteTimeout: 4 * time.Second, IdleTimeout: func() time.Duration { return 8 * time.Second }}
		a.encrypted.close = append(a.encrypted.close, func() { _ = server.Shutdown(); _ = listener.Close() })
		go server.ActivateAndServe()
	}
	if c.QUIC != "" {
		tlsConfig := cfg.Clone()
		tlsConfig.MinVersion = tls.VersionTLS13
		tlsConfig.NextProtos = []string{doq.Protocol}
		listener, err := quic.ListenAddr(c.QUIC, tlsConfig, &quic.Config{HandshakeIdleTimeout: 3 * time.Second, MaxIdleTimeout: 20 * time.Second, MaxIncomingStreams: 32, MaxIncomingUniStreams: -1})
		if err != nil {
			return err
		}
		ctx, cancel := context.WithCancel(context.Background())
		var workers sync.WaitGroup
		slots := make(chan struct{}, 32)
		a.encrypted.close = append(a.encrypted.close, func() { cancel(); _ = listener.Close(); workers.Wait() })
		workers.Go(func() {
			for {
				conn, err := listener.Accept(ctx)
				if err != nil {
					return
				}
				select {
				case slots <- struct{}{}:
				default:
					_ = conn.CloseWithError(3, "busy")
					continue
				}
				workers.Go(func() {
					defer func() { <-slots; _ = conn.CloseWithError(0, "closed") }()
					for {
						stream, err := conn.AcceptStream(ctx)
						if err != nil {
							return
						}
						_ = stream.SetDeadline(time.Now().Add(5 * time.Second))
						query, err := doq.Read(stream)
						if err != nil {
							stream.CancelRead(2)
							stream.CancelWrite(2)
							continue
						}
						reply := &packetReply{remote: conn.RemoteAddr()}
						a.e.ServeDNS(reply, query)
						if reply.message != nil {
							reply.message.Id = 0
							if doq.Write(stream, reply.message) == nil {
								_ = stream.Close()
								continue
							}
						}
						stream.CancelWrite(2)
					}
				})
			}
		})
	}
	return nil
}
func (a *app) protocolAction(data []byte) (any, error) {
	var req struct {
		Action string
		protocolConfig
	}
	if json.Unmarshal(data, &req) != nil {
		return nil, bad
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if req.Action == "list" {
		a.encrypted.mu.Lock()
		defer a.encrypted.mu.Unlock()
		return a.encrypted.cfg, nil
	}
	if req.Action != "save" || !req.protocolConfig.valid() {
		return nil, bad
	}
	if err := a.startProtocols(req.protocolConfig); err != nil {
		return nil, err
	}
	next := a.cfg
	next.Protocols = &req.protocolConfig
	if err := a.save(next); err != nil {
		old := protocolConfig{}
		if a.cfg.Protocols != nil {
			old = *a.cfg.Protocols
		}
		_ = a.startProtocols(old)
		return nil, err
	}
	return req.protocolConfig, nil
}
