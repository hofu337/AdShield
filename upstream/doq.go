package upstream

import (
	"adshield/internal/doq"
	"context"
	"net"
	"time"

	"github.com/miekg/dns"
	"github.com/quic-go/quic-go"
)

// A peer keeps one authenticated connection. Every exchange gets its own
// bidirectional stream. The caller bounds handshake and stream lifetime.
func (t *transport) session(ctx context.Context) (*quic.Conn, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return nil, net.ErrClosed
	}
	if t.conn != nil && t.conn.Context().Err() == nil {
		return t.conn, nil
	}
	cfg := t.tls.Clone()
	cfg.NextProtos = []string{doq.Protocol}
	c, err := quic.DialAddr(ctx, t.addr, cfg, &quic.Config{MaxIdleTimeout: idleTimeout, HandshakeIdleTimeout: attemptTimeout, MaxIncomingStreams: -1, MaxIncomingUniStreams: -1})
	if err != nil {
		return nil, err
	}
	t.conn = c
	return c, nil
}

func (t *transport) viaQUIC(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	conn, err := t.session(ctx)
	if err != nil {
		return nil, err
	}
	s, err := conn.OpenStreamSync(ctx)
	if err != nil {
		return nil, err
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(attemptTimeout)
	}
	if err = s.SetDeadline(deadline); err == nil {
		err = doq.Write(s, q)
	}
	if err != nil {
		s.CancelWrite(3)
		s.CancelRead(3)
		return nil, err
	}
	if err = s.Close(); err != nil {
		s.CancelRead(3)
		return nil, err
	}
	r, err := doq.Read(s)
	if err != nil {
		s.CancelRead(2)
	}
	return r, err
}
