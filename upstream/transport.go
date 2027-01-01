package upstream

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"sync"
	"syscall"
	"time"

	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
)

const (
	attemptTimeout = 2 * time.Second
	packetSize     = 1232
	idleLimit      = 4
	idleTimeout    = 30 * time.Second
	dnsMediaType   = "application/dns-message"
)

var (
	fastOpen        func(string, string, syscall.RawConn) error
	errInvalidReply = errors.New("DNS 上游响应无效")
)

// One transport per configured peer. An HTTP redirect, proxy setting or
// hostname lookup must never override the validated numeric destination.
type transport struct {
	target
	guard func(string) error
	dial  func(context.Context, string, string) (net.Conn, error)
	tls   *tls.Config
	http  *http.Client

	mu     sync.Mutex
	closed bool
	idle   []idleConn
	conn   *quic.Conn
}

type idleConn struct {
	conn  *tls.Conn
	until time.Time
}

func newTransport(t target, guard func(string) error) *transport {
	d := net.Dialer{Timeout: attemptTimeout, Control: fastOpen}
	tr := &transport{target: t, guard: guard, dial: d.DialContext}
	if t.serverName != "" {
		tr.tls = &tls.Config{MinVersion: tls.VersionTLS12, ServerName: t.serverName, ClientSessionCache: tls.NewLRUClientSessionCache(8)}
	}
	if t.httpsURL != "" {
		tr.http = &http.Client{
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			Timeout:       attemptTimeout,
			Transport: &http.Transport{
				DialContext:         tr.connect,
				TLSClientConfig:     tr.tls,
				ForceAttemptHTTP2:   true,
				MaxIdleConnsPerHost: idleLimit, MaxConnsPerHost: 8,
				IdleConnTimeout:        idleTimeout,
				MaxResponseHeaderBytes: 16384,
				DisableCompression:     true,
			},
		}
	}
	return tr
}

func (t *transport) connect(ctx context.Context, network, _ string) (net.Conn, error) {
	if err := t.guard(t.addr); err != nil {
		return nil, err
	}
	return t.dial(ctx, network, t.addr)
}

func (t *transport) exchange(ctx context.Context, q *dns.Msg, tcp bool) (*dns.Msg, error) {
	// Check again even when a live encrypted session is being reused.
	if err := t.guard(t.addr); err != nil {
		return nil, err
	}
	if t.doq {
		return t.viaQUIC(ctx, q)
	}
	if t.http != nil {
		return t.post(ctx, q)
	}
	client := dns.Client{Timeout: attemptTimeout, UDPSize: packetSize}
	if t.tls != nil {
		// The remote may have timed out an idle socket. Only retry a stale
		// connection, once, within the original request budget.
		c := t.take()
		for {
			reused := c != nil
			if !reused {
				conn, err := t.connect(ctx, "tcp", "")
				if err != nil {
					return nil, err
				}
				c = tls.Client(conn, t.tls)
				if err = c.HandshakeContext(ctx); err != nil {
					conn.Close()
					return nil, err
				}
			}
			m, _, err := client.ExchangeWithConnContext(ctx, q, &dns.Conn{Conn: c})
			if err == nil {
				t.put(c)
				return m, nil
			}
			c.NetConn().Close()
			if !reused || ctx.Err() != nil || errors.Is(err, dns.ErrId) {
				return nil, err
			}
			c = nil
		}
	}
	network := "udp"
	if tcp {
		network = "tcp"
	}
	conn, err := t.connect(ctx, network, "")
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	m, _, err := client.ExchangeWithConnContext(ctx, q, &dns.Conn{Conn: conn, UDPSize: packetSize})
	return m, err
}

func (t *transport) post(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	body, err := q.Pack()
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.httpsURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", dnsMediaType)
	req.Header.Set("Accept", dnsMediaType)
	resp, err := t.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	media, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || media != dnsMediaType || resp.StatusCode != http.StatusOK || resp.ContentLength > dns.MaxMsgSize {
		return nil, errInvalidReply
	}
	wire, err := io.ReadAll(io.LimitReader(resp.Body, dns.MaxMsgSize+1))
	if err != nil {
		return nil, err
	}
	m := new(dns.Msg)
	if len(wire) > dns.MaxMsgSize || m.Unpack(wire) != nil {
		return nil, errInvalidReply
	}
	return m, nil
}

func (t *transport) take() *tls.Conn {
	t.mu.Lock()
	defer t.mu.Unlock()
	for len(t.idle) > 0 {
		i := len(t.idle) - 1
		c := t.idle[i]
		t.idle[i] = idleConn{}
		t.idle = t.idle[:i]
		if time.Now().Before(c.until) {
			return c.conn
		}
		c.conn.NetConn().Close()
	}
	return nil
}

func (t *transport) put(c *tls.Conn) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed || len(t.idle) >= idleLimit {
		c.NetConn().Close()
		return
	}
	t.idle = append(t.idle, idleConn{c, time.Now().Add(idleTimeout)})
}

func (t *transport) close() {
	if t.http != nil {
		t.http.CloseIdleConnections()
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
	if t.conn != nil {
		_ = t.conn.CloseWithError(0, "")
		t.conn = nil
	}
	for _, c := range t.idle {
		c.conn.NetConn().Close()
	}
	t.idle = nil
}
