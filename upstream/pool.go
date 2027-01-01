package upstream

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miekg/dns"
)

const probeInterval = 30 * time.Second

type peer struct {
	*transport
	noECSUntil     atomic.Int64
	unhealthyUntil atomic.Int64
}

// Pool is immutable except for peer health, session and ECS capability state.
// Call Close when retiring a configuration to drain requests and stop probes.
type Pool struct {
	peers  []*peer
	mu     sync.Mutex
	closed bool
	stop   context.CancelFunc
	active sync.WaitGroup
}

func New(spec string, guard func(string) error) (*Pool, error) {
	targets, err := targets(spec, guard)
	if err != nil {
		return nil, err
	}
	p := new(Pool)
	for _, t := range targets {
		p.peers = append(p.peers, &peer{transport: newTransport(t, guard)})
	}
	return p, nil
}

// Start enables bounded failover probes. No background network traffic is
// generated for an empty configuration or a single resolver.
func (p *Pool) Start(ctx context.Context) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.stop != nil || len(p.peers) < 2 {
		return
	}
	ctx, p.stop = context.WithCancel(ctx)
	p.active.Go(func() {
		tick := time.NewTicker(probeInterval)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				p.probe(ctx)
			}
		}
	})
}

func (p *Pool) probe(ctx context.Context) {
	q := new(dns.Msg).SetQuestion(".", dns.TypeNS)
	for _, peer := range p.peers {
		if ctx.Err() != nil {
			return
		}
		m, code := peer.query(ctx, q, false, netip.Prefix{})
		if ctx.Err() != nil {
			return
		}
		if code == "" && m.Rcode == dns.RcodeSuccess {
			peer.unhealthyUntil.Store(0)
		} else {
			peer.markFailed()
		}
	}
}

func (p *Pool) Close() {
	p.mu.Lock()
	p.closed = true
	if p.stop != nil {
		p.stop()
	}
	p.mu.Unlock()
	p.active.Wait()
	for _, peer := range p.peers {
		peer.close()
	}
}

func (p *peer) markFailed() { p.unhealthyUntil.Store(time.Now().Add(2 * probeInterval).UnixNano()) }

// Exchange uses longest matching ECS prefix then configuration order, with
// unhealthy endpoints tried only after healthy ones. No peer outside the
// administrator's matching groups is contacted.
func (p *Pool) Exchange(ctx context.Context, q *dns.Msg, tcp bool) (*dns.Msg, string) {
	if len(p.peers) == 0 {
		return nil, "NO_UPSTREAM"
	}
	if q == nil || q.Response || q.Opcode != dns.OpcodeQuery || len(q.Question) != 1 || len(q.Answer) != 0 || len(q.Ns) != 0 {
		return nil, "INVALID_QUERY"
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return nil, "TRANSPORT"
	}
	p.active.Add(1)
	p.mu.Unlock()
	defer p.active.Done()
	ctx, cancel := context.WithTimeout(ctx, 2*attemptTimeout)
	defer cancel()
	src := queryPrefix(q)
	now := time.Now().UnixNano()
	var ranked [maxPeers]struct {
		peer     *peer
		priority int
	}
	n := 0
	for _, peer := range p.peers {
		bits := peer.match(src)
		if bits < 0 {
			continue
		}
		if peer.unhealthyUntil.Load() <= now {
			bits += 129
		}
		i := n
		for i > 0 && ranked[i-1].priority < bits {
			ranked[i] = ranked[i-1]
			i--
		}
		ranked[i].peer, ranked[i].priority = peer, bits
		n++
	}
	var last *dns.Msg
	code := "TRANSPORT"
	for _, r := range ranked[:n] {
		if ctx.Err() != nil {
			if last == nil {
				code = errorCode(ctx.Err())
			}
			break
		}
		m, c := r.peer.query(ctx, q, tcp, src)
		if c == "" {
			r.peer.unhealthyUntil.Store(0)
			return m, ""
		}
		// DNS policy refusals are definitive and do not imply an unhealthy
		// resolver. In particular, never evade a refusal via a second peer.
		if c == "REFUSED" || c == "UPSTREAM_ERROR" {
			return m, c
		}
		if ctx.Err() == nil {
			r.peer.markFailed()
		}
		if last == nil || m != nil {
			last, code = m, c
		}
	}
	return last, code
}

func (p *peer) query(ctx context.Context, q *dns.Msg, tcp bool, src netip.Prefix) (*dns.Msg, string) {
	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()
	out := q.Copy()
	if p.noECSUntil.Load() > time.Now().UnixNano() {
		src = netip.Prefix{}
	}
	replaceECS(out, src)
	if opt := out.IsEdns0(); opt != nil {
		opt.SetUDPSize(min(packetSize, max(dns.MinMsgSize, opt.UDPSize())))
	}
	for {
		out.Id = dns.Id()
		if p.http != nil || p.doq {
			out.Id = 0
		}
		m, err := p.exchange(ctx, out, tcp)
		if err != nil {
			return nil, errorCode(err)
		}
		if m == nil || !m.Response || m.Opcode != dns.OpcodeQuery || m.Id != out.Id {
			return nil, "INVALID_REPLY"
		}
		// A format-error response may omit the question section entirely.
		if m.Rcode == dns.RcodeFormatError && src.IsValid() && (len(m.Question) == 0 || sameQuestion(out, m)) {
			p.noECSUntil.Store(time.Now().Add(time.Hour).UnixNano())
			src = netip.Prefix{}
			replaceECS(out, src)
			continue
		}
		if !sameQuestion(out, m) || !consumeECS(m, src) {
			return nil, "INVALID_REPLY"
		}
		if m.Truncated {
			if tcp || p.tls != nil {
				return nil, "INVALID_REPLY"
			}
			tcp = true
			continue
		}
		m.Id = q.Id
		switch m.Rcode {
		case dns.RcodeSuccess, dns.RcodeNameError:
			return m, ""
		case dns.RcodeRefused:
			return m, "REFUSED"
		case dns.RcodeServerFailure:
			return m, "SERVFAIL"
		default:
			return m, "UPSTREAM_ERROR"
		}
	}
}

func sameQuestion(q, m *dns.Msg) bool {
	if len(m.Question) != 1 {
		return false
	}
	a, b := q.Question[0], m.Question[0]
	return a.Qtype == b.Qtype && a.Qclass == b.Qclass && strings.EqualFold(a.Name, b.Name)
}

func errorCode(err error) string {
	var netErr net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return "TIMEOUT"
	case errors.Is(err, dns.ErrId), errors.Is(err, errInvalidReply):
		return "INVALID_REPLY"
	default:
		return "TRANSPORT"
	}
}
