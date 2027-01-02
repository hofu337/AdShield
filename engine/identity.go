package engine

import (
	"github.com/miekg/dns"
	"net/netip"
	"slices"
)

// Only enable behind a local relay which replaces client-supplied metadata.
func (e *Engine) TrustRelay(on bool) { e.trustRelay.Store(on) }
func relayIdentity(q *dns.Msg, peer netip.Addr, trust bool) (*dns.Msg, string) {
	src := peer.Unmap().String()
	o := q.IsEdns0()
	if o == nil || len(o.Option) == 0 {
		return q, src
	}
	trusted := trust && peer.Unmap().IsLoopback() && len(q.Extra) == 1 && o.Version() == 0
	var ip string
	var ecsCount int
	clean := q.Copy()
	for _, rr := range clean.Extra {
		opt, ok := rr.(*dns.OPT)
		if !ok {
			continue
		}
		opt.Option = slices.DeleteFunc(opt.Option, func(v dns.EDNS0) bool {
			switch v.Option() {
			case 65001, 65073, 65074:
				return true
			case dns.EDNS0SUBNET:
				ecsCount++
				x, ok := v.(*dns.EDNS0_SUBNET)
				if !ok {
					return true
				}
				a, ok := netip.AddrFromSlice(x.Address)
				if !ok {
					return true
				}
				a = a.Unmap()
				if !a.IsPrivate() {
					return false
				}
				if x.SourceScope == 0 && int(x.SourceNetmask) == a.BitLen() && (x.Family == 1 && a.Is4() || x.Family == 2 && a.Is6()) {
					ip = a.String()
				}
				return true
			}
			return false
		})
	}
	if !trusted || ecsCount > 1 {
		return clean, src
	}
	if ip != "" {
		src = ip
	}
	return clean, src
}
