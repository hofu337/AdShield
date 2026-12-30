package engine

import (
	"encoding/json"
	"maps"
	"net/netip"
	"slices"
)

// Exact exceptions belong to a single source address. Slices are immutable
// after commit so requests never contend with policy edits or disk writes.
type clientRules struct {
	Allow []string `json:"allow"`
	Deny  []string `json:"deny"`
}

func clientAddr(raw string) string {
	a, err := netip.ParseAddr(raw)
	if err != nil || a.Zone() != "" || !local(a) || a.Unmap().IsLoopback() {
		return ""
	}
	return a.Unmap().String()
}

func normalizedRules(names []string) ([]string, error) {
	if len(names) > 256 {
		return nil, invalid
	}
	for i, name := range names {
		names[i] = host(name)
		if names[i] == "" {
			return nil, invalid
		}
	}
	slices.Sort(names)
	return slices.Compact(names), nil
}

func validClients(m map[string]clientRules) bool {
	if len(m) > 128 {
		return false
	}
	count := 0
	for ip, rules := range m {
		if ip == "" || clientAddr(ip) != ip || len(rules.Allow)+len(rules.Deny) == 0 {
			return false
		}
		for _, names := range [][]string{rules.Allow, rules.Deny} {
			if len(names) > 256 {
				return false
			}
			for i, n := range names {
				if n == "" || host(n) != n || i > 0 && names[i-1] >= n {
					return false
				}
			}
			count += len(names)
		}
		for _, n := range rules.Deny {
			if _, ok := slices.BinarySearch(rules.Allow, n); ok {
				return false
			}
		}
	}
	return count <= 4096
}

func (e *Engine) editClient(r request, data json.RawMessage) (any, error) {
	if r.Action == "list" {
		clients := e.live.Load().Clients
		if clients == nil {
			return map[string]clientRules{}, nil
		}
		return clients, nil
	}
	ip := clientAddr(r.Device)
	if ip == "" {
		return nil, invalid
	}
	e.tx.Lock()
	defer e.tx.Unlock()
	p := e.live.Load().clone()
	p.Clients = maps.Clone(p.Clients)
	if p.Clients == nil {
		p.Clients = map[string]clientRules{}
	}
	switch r.Action {
	case "remove":
		if _, ok := p.Clients[ip]; !ok {
			return nil, invalid
		}
		delete(p.Clients, ip)
	case "add", "edit":
		if _, exists := p.Clients[ip]; exists != (r.Action == "edit") {
			return nil, invalid
		}
		var c clientRules
		if json.Unmarshal(data, &c) != nil {
			return nil, invalid
		}
		var err error
		if c.Allow, err = normalizedRules(c.Allow); err != nil {
			return nil, err
		}
		if c.Deny, err = normalizedRules(c.Deny); err != nil {
			return nil, err
		}
		c.Deny = slices.DeleteFunc(c.Deny, func(n string) bool { _, ok := slices.BinarySearch(c.Allow, n); return ok })
		p.Clients[ip] = c
	default:
		return nil, invalid
	}
	if !validClients(p.Clients) {
		return nil, invalid
	}
	if err := e.commit(p); err != nil {
		return nil, err
	}
	e.Log("config", "client rules "+r.Action+" "+ip)
	return struct{}{}, nil
}

func (p *policy) clientDecision(n string, now int64, c clientRules) decision {
	if _, ok := slices.BinarySearch(c.Allow, n); ok {
		return decision{scoped: true, source: "device"}
	}
	d := p.decide(n, now)
	// A global exception, including inherited and temporary allow entries,
	// always wins. Do not promote local manual decisions to global rules.
	if d.protected || (!d.block && d.hit != "") {
		return d
	}
	if _, ok := slices.BinarySearch(c.Deny, n); ok {
		return decision{block: true, scoped: true, source: "device"}
	}
	return d
}
