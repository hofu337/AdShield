//go:build !dnscore

package main

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The inventory is local administrator state. Restoring a DNS policy or
// changing settings cannot replace a locked record. Binding pins one IP,
// never credentials or any settings on the other device.
type routerRecord struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Bound    string `json:"bound"`
	Locked   bool   `json:"locked"`
	Revision string `json:"revision"`
}
type routerCheck struct {
	Checked   int64  `json:"checked"`
	Reachable bool   `json:"reachable"`
	Endpoint  string `json:"endpoint"`
}
type routerView struct {
	routerRecord
	routerCheck
	Filtered int64 `json:"filtered"`
	Blocked  int64 `json:"blocked"`
}

func managementIP(ip netip.Addr) bool {
	if ip.Is4In6() || ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() {
		return false
	}
	if ip.Zone() != "" {
		return ip.Is6() && ip.IsLinkLocalUnicast() && len(ip.Zone()) <= 15 && strings.Trim(ip.Zone(), "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-") == ""
	}
	return ip.IsPrivate()
}

func routerHost(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") && strings.Contains(s, ":") {
		s = s[1 : len(s)-1]
	}
	if ip, err := netip.ParseAddr(s); err == nil {
		if managementIP(ip) {
			return ip.String()
		}
		return ""
	}
	s = strings.ToLower(strings.TrimSuffix(s, "."))
	if len(s) > 253 || s == "localhost" || strings.HasSuffix(s, ".localhost") || strings.Trim(s, ".0123456789") == "" {
		return ""
	}
	for _, label := range strings.Split(s, ".") {
		if len(label) < 1 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' || strings.Trim(label, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return ""
		}
	}
	return s
}

func validRouters(rows []routerRecord) bool {
	if len(rows) > 64 {
		return false
	}
	seen := map[string]bool{}
	for _, r := range rows {
		if len(r.ID) != 24 || len(r.Revision) != 24 || strings.Trim(r.ID+r.Revision, "abcdef0123456789") != "" || r.Name == "" || utf8.RuneCountInString(r.Name) > 64 || strings.IndexFunc(r.Name, unicode.IsControl) >= 0 || r.Host == "" || routerHost(r.Host) != r.Host || r.Locked && r.Bound == "" {
			return false
		}
		for _, k := range []string{"id:" + r.ID, "host:" + r.Host} {
			if seen[k] {
				return false
			}
			seen[k] = true
		}
		if r.Bound != "" {
			ip, err := netip.ParseAddr(r.Bound)
			if err != nil || !managementIP(ip) || ip.String() != r.Bound || seen["bound:"+r.Bound] {
				return false
			}
			if literal, err := netip.ParseAddr(r.Host); err == nil && literal != ip {
				return false
			}
			seen["bound:"+r.Bound] = true
		}
	}
	return true
}

// Reject mixed public/private results. Dial only a checked numeric address,
// even if the management hostname changes while a check is in progress.
func resolveRouter(ctx context.Context, host string) (string, error) {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return "", conflict
	}
	for _, ip := range ips {
		if !managementIP(ip.Unmap()) {
			return "", bad
		}
	}
	return ips[0].Unmap().String(), nil
}
func checkRouter(ctx context.Context, ip string) routerCheck {
	check := routerCheck{Endpoint: ip}
	dial := net.Dialer{Timeout: 1300 * time.Millisecond}
	for _, port := range []string{"443", "80"} {
		c, err := dial.DialContext(ctx, "tcp", net.JoinHostPort(ip, port))
		if err == nil {
			c.Close()
			check.Reachable = true
			check.Endpoint = net.JoinHostPort(ip, port)
			break
		}
	}
	check.Checked = time.Now().Unix()
	return check
}

func (a *app) routerAction(b []byte) (any, error) {
	var q struct {
		Action, ID, Name, Host, Revision string
		Confirm                          bool
	}
	if json.Unmarshal(b, &q) != nil {
		return nil, bad
	}
	if q.Action == "list" {
		hardware := a.networkHardware()
		traffic := a.e.DNSActivity()
		a.mu.Lock()
		defer a.mu.Unlock()
		views := make([]routerView, 0, len(a.cfg.Routers))
		for _, r := range a.cfg.Routers {
			v := routerView{routerRecord: r, routerCheck: a.routerChecks[r.ID]}
			if r.Bound != "" {
				activity := traffic[r.Bound]
				v.Filtered = activity.Filtered
				v.Blocked = activity.Blocked
			}
			views = append(views, v)
		}
		return object{"routers": views, "hardware": hardware}, nil
	}
	find := func() int {
		return slices.IndexFunc(a.cfg.Routers, func(r routerRecord) bool { return r.ID == q.ID && r.Revision == q.Revision })
	}
	var pin string
	var result routerCheck
	if q.Action == "bind" || q.Action == "test" {
		if !a.routerProbe.TryLock() {
			return nil, conflict
		}
		defer a.routerProbe.Unlock()
		a.mu.Lock()
		i := find()
		if i < 0 {
			a.mu.Unlock()
			return nil, conflict
		}
		r := a.cfg.Routers[i]
		last := a.routerChecks[q.ID]
		a.mu.Unlock()
		if q.Action == "bind" && (r.Locked || r.Bound != "") {
			return nil, conflict
		}
		if q.Action == "test" && time.Now().Unix()-last.Checked < 3 {
			return nil, conflict
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		pin = r.Bound
		if pin == "" {
			var err error
			if pin, err = resolveRouter(ctx, r.Host); err != nil {
				return nil, err
			}
		}
		if q.Action == "test" {
			result = checkRouter(ctx, pin)
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.cfg
	c.Routers = slices.Clone(c.Routers)
	i := find()
	if q.Action == "add" {
		if q.ID != "" || len(c.Routers) >= 64 {
			return nil, bad
		}
		i = len(c.Routers)
		c.Routers = append(c.Routers, routerRecord{ID: secret(12)})
	} else if i < 0 {
		return nil, conflict
	}
	r := &c.Routers[i]
	if q.Action == "test" {
		if a.routerChecks == nil {
			a.routerChecks = map[string]routerCheck{}
		}
		a.routerChecks[r.ID] = result
		return result, nil
	}
	if r.Locked && q.Action != "unlock" {
		return nil, conflict
	}
	switch q.Action {
	case "add", "edit":
		name, host := strings.TrimSpace(q.Name), routerHost(q.Host)
		if name == "" || host == "" {
			return nil, bad
		}
		if host != r.Host {
			r.Bound = ""
		}
		r.Name = name
		r.Host = host
	case "bind":
		r.Bound = pin
	case "lock":
		if r.Bound == "" {
			return nil, bad
		}
		r.Locked = true
	case "unlock":
		if !q.Confirm || !r.Locked {
			return nil, bad
		}
		r.Locked = false
	case "remove":
		if !q.Confirm {
			return nil, bad
		}
	default:
		return nil, bad
	}
	r.Revision = secret(12)
	if q.Action == "remove" {
		c.Routers = slices.Delete(c.Routers, i, i+1)
	}
	if !validRouters(c.Routers) {
		return nil, conflict
	}
	if err := a.save(c); err != nil {
		return nil, err
	}
	if q.Action == "remove" || q.Action == "edit" || q.Action == "bind" {
		delete(a.routerChecks, q.ID)
	}
	a.e.Log("config", "router "+q.Action)
	return nil, nil
}
