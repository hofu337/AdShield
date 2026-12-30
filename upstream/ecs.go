// Package upstream forwards DNS requests only to administrator-selected peers.
package upstream

import (
	"net/netip"
	"slices"

	"github.com/miekg/dns"
)

var cgnat = netip.MustParsePrefix("100.64.0.0/10")

// ECSKey is the only client subnet the caller may use in the cache key. No
// subnet is synthesized from the source address of the DNS request.
func ECSKey(q *dns.Msg) string {
	if prefix := queryPrefix(q); prefix.IsValid() {
		return prefix.String()
	}
	return ""
}

func queryPrefix(q *dns.Msg) netip.Prefix {
	var zero netip.Prefix
	var ecs *dns.EDNS0_SUBNET
	seen := false
	for _, rr := range q.Extra {
		opt, ok := rr.(*dns.OPT)
		if !ok {
			continue
		}
		if seen || opt.Version() != 0 {
			return zero
		}
		seen = true
		for _, o := range opt.Option {
			if o.Option() != dns.EDNS0SUBNET {
				continue
			}
			if ecs != nil {
				return zero
			}
			ecs, ok = o.(*dns.EDNS0_SUBNET)
			if !ok {
				return zero
			}
		}
	}
	if ecs == nil || ecs.SourceScope != 0 || ecs.SourceNetmask == 0 {
		return zero
	}
	ip, ok := netip.AddrFromSlice(ecs.Address)
	if !ok {
		return zero
	}
	ip = ip.Unmap()
	bits := int(ecs.SourceNetmask)
	if bits > ip.BitLen() || !ip.IsGlobalUnicast() || ip.IsPrivate() || cgnat.Contains(ip) {
		return zero
	}
	switch {
	case ecs.Family == 1 && ip.Is4():
		bits = min(bits, 24)
	case ecs.Family == 2 && ip.Is6():
		bits = min(bits, 56)
	default:
		return zero
	}
	p := netip.PrefixFrom(ip, bits).Masked()
	if !p.Addr().IsGlobalUnicast() || p.Addr().IsPrivate() || cgnat.Contains(p.Addr()) {
		return zero
	}
	return p
}

// replaceECS operates on a private message copy. miekg/dns shares the net.IP
// backing array across copies, so never mutate the existing subnet in place.
func replaceECS(m *dns.Msg, prefix netip.Prefix) {
	for _, rr := range m.Extra {
		opt, ok := rr.(*dns.OPT)
		if !ok {
			continue
		}
		opt.Option = slices.DeleteFunc(opt.Option, func(o dns.EDNS0) bool { return o.Option() == dns.EDNS0SUBNET })
		if !prefix.IsValid() {
			continue
		}
		family := uint16(1)
		if prefix.Addr().Is6() {
			family = 2
		}
		opt.Option = append(opt.Option, &dns.EDNS0_SUBNET{
			Code: dns.EDNS0SUBNET, Family: family, SourceNetmask: uint8(prefix.Bits()), Address: prefix.Addr().AsSlice(),
		})
	}
}

// Never return the upstream's client data or retain it in a cached answer.
// Reject replies for a different subnet rather than caching them under ours.
func consumeECS(m *dns.Msg, sent netip.Prefix) bool {
	seen := false
	for _, rr := range m.Extra {
		opt, ok := rr.(*dns.OPT)
		if !ok {
			continue
		}
		for _, o := range opt.Option {
			if o.Option() != dns.EDNS0SUBNET {
				continue
			}
			ecs, ok := o.(*dns.EDNS0_SUBNET)
			if !ok || seen || !sent.IsValid() || int(ecs.SourceNetmask) != sent.Bits() {
				return false
			}
			ip, ok := netip.AddrFromSlice(ecs.Address)
			if !ok || ip.Unmap() != sent.Addr() || (ecs.Family != 1 || !sent.Addr().Is4()) && (ecs.Family != 2 || !sent.Addr().Is6()) {
				return false
			}
			seen = true
		}
	}
	if seen {
		replaceECS(m, netip.Prefix{})
	}
	return true
}
