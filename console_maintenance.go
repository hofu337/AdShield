package main

import (
	"path/filepath"
	"runtime"
	"time"
)

// Resolve the two rule files from the service data root. A web request
// cannot choose a file, replace a listener or restart any network service.
func (a *app) reloadLocal() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	dir := filepath.Dir(a.dir)
	next, err := loadSettings(dir)
	if err != nil {
		return err
	}
	if next.Web != a.actual.Web || next.DNS != a.actual.DNS {
		return conflict
	}
	if err = loadRules(a.e, dir, next); err != nil {
		return err
	}
	a.cfg.Settings.Upstream = next.Upstream
	return nil
}

// Whitelist aggregate fields. Log messages, host names, addresses, secrets,
// subscription URLs and arbitrary keys from the stats file must never escape.
func (a *app) diagnosticsBundle() object {
	a.mu.Lock()
	configured := a.cfg.Settings.Upstream != ""
	password := a.cfg.PasswordHash != ""
	auto := !a.cfg.DisableUpdateChecks
	a.mu.Unlock()
	c := a.e.DNSStats()
	failures := map[string]uint64{}
	for _, code := range []string{"TIMEOUT", "REFUSED", "SERVFAIL", "NO_UPSTREAM", "TRANSPORT", "BUSY", "WRITE_FAILED", "UPSTREAM_ERROR", "INVALID_REPLY"} {
		if n := c.DNSErrors[code]; n != 0 {
			failures[code] = n
		}
	}
	return object{
		"version": version, "os": runtime.GOOS, "arch": runtime.GOARCH, "time": time.Now().UTC(),
		"dnsRunning": a.e.Running(), "upstreamConfigured": configured, "passwordEnabled": password,
		"autoUpdateChecks": auto, "loadedDomains": a.e.LoadedDomains(), "requests": c.Requests, "blocked": c.Total,
		"allowed": c.Allowed, "unmatched": c.Unmatched, "excluded": c.Excluded, "dnsErrors": failures,
	}
}
