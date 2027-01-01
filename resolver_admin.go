package main

import (
	"adshield/engine"
	"adshield/netguard"
	"adshield/upstream"
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/miekg/dns"
)

type resolverConfig struct {
	engine.ResolverOptions
	Upstream  string `json:"upstream"`
	Fallback  string `json:"fallback"`
	Bootstrap string `json:"bootstrap"`
}

func (a *app) resolver() resolverConfig {
	if a.cfg.Resolver != nil {
		return *a.cfg.Resolver
	}
	return resolverConfig{ResolverOptions: engine.ResolverOptions{Cache: true, IPv6: true}, Upstream: a.cfg.Settings.Upstream}
}
func resolverSpec(ctx context.Context, c resolverConfig) (string, error) {
	bootstrap := []string{}
	for _, line := range strings.Fields(c.Bootstrap) {
		addr, err := netip.ParseAddrPort(endpoint(line, 53))
		if err != nil || netguard.ValidateUpstream(addr.String()) != nil {
			return "", bad
		}
		bootstrap = append(bootstrap, addr.String())
	}
	if len(bootstrap) > 4 || !c.Valid() {
		return "", bad
	}
	var result []string
	for _, entry := range strings.FieldsFunc(c.Upstream+"\n"+c.Fallback, func(r rune) bool { return r == '\n' || r == ',' }) {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		// Existing encrypted targets already support fixed-IP bootstrap syntax.
		if upstream.Validate(entry, netguard.ValidateUpstream) != nil {
			host := ""
			for _, prefix := range []string{"https://", "tls://", "quic://"} {
				if rest, ok := strings.CutPrefix(entry, prefix); ok {
					host = strings.SplitN(rest, "/", 2)[0]
					break
				}
			}
			if host == "" || len(bootstrap) == 0 || strings.Contains(entry, "#") {
				return "", bad
			}
			if h, _, err := net.SplitHostPort(host); err == nil {
				host = h
			}
			found := ""
			for _, server := range bootstrap {
				for _, kind := range []uint16{dns.TypeA, dns.TypeAAAA} {
					q := new(dns.Msg).SetQuestion(dns.Fqdn(host), kind)
					reply, _, err := (&dns.Client{Timeout: time.Second}).ExchangeContext(ctx, q, server)
					if err != nil || reply.Rcode != dns.RcodeSuccess {
						continue
					}
					for _, rr := range reply.Answer {
						switch record := rr.(type) {
						case *dns.A:
							found = record.A.String()
						case *dns.AAAA:
							found = record.AAAA.String()
						}
						if found != "" {
							break
						}
					}
					if found != "" {
						break
					}
				}
				if found != "" {
					break
				}
			}
			if found == "" {
				return "", bad
			}
			entry += "#" + found
		}
		result = append(result, entry)
	}
	spec := strings.Join(result, ",")
	return spec, upstream.Validate(spec, netguard.ValidateUpstream)
}
func (a *app) resolverAction(data []byte) (any, error) {
	var req struct {
		Action string
		resolverConfig
	}
	if json.Unmarshal(data, &req) != nil {
		return nil, bad
	}
	a.mu.Lock()
	current := a.resolver()
	a.mu.Unlock()
	switch req.Action {
	case "list":
		return current, nil
	case "guide":
		addresses := []string{}
		for _, addr := range []string{a.actual.DNS, netguard.IPv6} {
			addresses = append(addresses, addr)
		}
		ints, _ := net.Interfaces()
		candidates := []string{}
		for _, iface := range ints {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			items, _ := iface.Addrs()
			for _, item := range items {
				ip, _, err := net.ParseCIDR(item.String())
				if err == nil && ip.IsPrivate() {
					candidates = append(candidates, ip.String())
				}
			}
		}
		return object{"listening": addresses, "interfaces": candidates, "relay": a.actual.TrustRelay}, nil
	case "test", "save":
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		spec, err := resolverSpec(ctx, req.resolverConfig)
		if err != nil {
			return nil, bad
		}
		if req.Action == "test" {
			if spec == "" {
				return object{"ok": false, "code": "NO_UPSTREAM"}, nil
			}
			pool, err := upstream.New(spec, netguard.ValidateUpstream)
			if err != nil {
				return nil, bad
			}
			defer pool.Close()
			start := time.Now()
			_, code := pool.Exchange(ctx, new(dns.Msg).SetQuestion("example.org.", dns.TypeA), false)
			return object{"ok": code == "", "code": code, "ms": float64(time.Since(start)) / float64(time.Millisecond)}, nil
		}
		a.mu.Lock()
		defer a.mu.Unlock()
		old := a.cfg
		next := a.cfg
		next.Resolver = &req.resolverConfig
		next.Settings.Upstream = spec
		if err = a.e.SetUpstream(spec); err != nil {
			return nil, bad
		}
		if err = a.e.ConfigureResolver(req.ResolverOptions); err != nil {
			_ = a.e.SetUpstream(old.Settings.Upstream)
			return nil, bad
		}
		if err = a.save(next); err != nil {
			_ = a.e.SetUpstream(old.Settings.Upstream)
			_ = a.e.ConfigureResolver(current.ResolverOptions)
			return nil, err
		}
		return req.resolverConfig, nil
	}
	return nil, bad
}
