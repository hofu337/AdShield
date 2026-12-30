package engine

import (
	"encoding/json"
	"net"
	"net/netip"
	"slices"

	"github.com/miekg/dns"
)

type bypassList struct {
	IPs  []string `json:"ips"`
	MACs []string `json:"macs"`
}

func (b bypassList) normalize() (bypassList, error) {
	out := bypassList{[]string{}, []string{}}
	if len(b.IPs)+len(b.MACs) > 512 {
		return out, invalid
	}
	for _, raw := range b.IPs {
		ip, err := netip.ParseAddr(raw)
		if err != nil || !ip.IsPrivate() || ip.Zone() != "" || ip.Is4In6() {
			return out, invalid
		}
		out.IPs = append(out.IPs, ip.String())
	}
	for _, raw := range b.MACs {
		m, err := net.ParseMAC(raw)
		if err != nil || len(m) != 6 || m[0]&1 != 0 || m.String() == "00:00:00:00:00:00" {
			return out, invalid
		}
		out.MACs = append(out.MACs, m.String())
	}
	slices.Sort(out.IPs)
	slices.Sort(out.MACs)
	out.IPs = slices.Compact(out.IPs)
	out.MACs = slices.Compact(out.MACs)
	return out, nil
}
func (b bypassList) contains(ip, mac string) bool {
	_, ok := slices.BinarySearch(b.IPs, ip)
	if ok || mac == "" {
		return ok
	}
	_, ok = slices.BinarySearch(b.MACs, mac)
	return ok
}
func (e *Engine) editBypass(action string, data json.RawMessage) (any, error) {
	if action == "list" {
		return e.live.Load().Bypass.normalize()
	}
	var req struct{ IPs, MACs []string }
	if action != "set" || json.Unmarshal(data, &req) != nil || req.IPs == nil || req.MACs == nil {
		return nil, invalid
	}
	normalized, err := (bypassList{req.IPs, req.MACs}).normalize()
	if err != nil {
		return nil, err
	}
	e.tx.Lock()
	defer e.tx.Unlock()
	p := e.live.Load().clone()
	p.Bypass = normalized
	if err = e.commit(p); err != nil {
		return nil, err
	}
	return normalized.normalize()
}

// Only enable behind a local relay which replaces client-supplied metadata.
func (e *Engine) TrustRelay(on bool) { e.trustRelay.Store(on) }
func relayIdentity(q *dns.Msg, peer netip.Addr, trust bool) (*dns.Msg, string, string) {
	src := peer.Unmap().String()
	o := q.IsEdns0()
	if o == nil || len(o.Option) == 0 {
		return q, src, ""
	}
	trusted := trust && peer.Unmap().IsLoopback() && len(q.Extra) == 1 && o.Version() == 0
	var ip, mac string
	var ecsCount, macCount int
	clean := q.Copy()
	for _, rr := range clean.Extra {
		opt, ok := rr.(*dns.OPT)
		if !ok {
			continue
		}
		opt.Option = slices.DeleteFunc(opt.Option, func(v dns.EDNS0) bool {
			switch v.Option() {
			case 65001, 65073, 65074:
				macCount++
				if x, ok := v.(*dns.EDNS0_LOCAL); ok && x.Code == 65001 && len(x.Data) == 6 {
					mac = net.HardwareAddr(x.Data).String()
				}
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
	if !trusted || ecsCount > 1 || macCount > 1 {
		return clean, src, ""
	}
	if ip != "" {
		src = ip
	}
	return clean, src, mac
}
