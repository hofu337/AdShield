package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
)

// The console can prepare a standalone Kea DHCPv4 configuration. Deployment
// requires the administrator's DHCP service and never edits the router UCI.
func (a *app) dhcpAction(data []byte) (any, error) {
	var req struct{ Action, Interface, Start, End, Gateway string }
	if json.Unmarshal(data, &req) != nil {
		return nil, bad
	}
	switch req.Action {
	case "list":
		occupied := false
		known := false
		for _, file := range []string{"/proc/net/udp", "/proc/net/udp6"} {
			raw, err := os.ReadFile(file)
			if err != nil {
				continue
			}
			known = true
			for line := range strings.SplitSeq(string(raw), "\n") {
				fields := strings.Fields(line)
				if len(fields) > 1 && strings.HasSuffix(fields[1], ":0043") {
					occupied = true
				}
			}
		}
		return object{"enabled": false, "occupied": occupied, "detected": known, "provider": "kea"}, nil
	case "generate":
		iface, err := net.InterfaceByName(req.Interface)
		if err != nil || iface.Flags&net.FlagLoopback != 0 {
			return nil, bad
		}
		start, err := netip.ParseAddr(req.Start)
		if err != nil || !start.Is4() || !start.IsPrivate() {
			return nil, bad
		}
		end, err := netip.ParseAddr(req.End)
		if err != nil || !end.Is4() || start.Compare(end) > 0 {
			return nil, bad
		}
		gateway, err := netip.ParseAddr(req.Gateway)
		if err != nil || !gateway.Is4() {
			return nil, bad
		}
		items, err := iface.Addrs()
		if err != nil {
			return nil, bad
		}
		subnet := ""
		for _, item := range items {
			prefix, err := netip.ParsePrefix(item.String())
			if err == nil && prefix.Contains(start) && prefix.Contains(end) && prefix.Contains(gateway) {
				subnet = prefix.Masked().String()
				break
			}
		}
		if subnet == "" {
			return nil, bad
		}
		cfg := object{"Dhcp4": object{
			"interfaces-config": object{"interfaces": []string{iface.Name}},
			"lease-database":    object{"type": "memfile", "persist": true, "name": "/var/lib/kea/adshield-leases.csv"},
			"valid-lifetime":    3600,
			"subnet4": []object{{"id": 1, "subnet": subnet, "pools": []object{{"pool": fmt.Sprintf("%s - %s", start, end)}},
				"option-data": []object{{"name": "routers", "data": gateway.String()}}}},
		}}
		raw, err := json.MarshalIndent(cfg, "", "  ")
		return object{"config": string(raw)}, err
	}
	return nil, bad
}
