package main

import (
	"adshield/engine"
	"adshield/netguard"
	"adshield/upstream"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type object = map[string]any
type settings struct {
	TrustRelay bool   `json:"-"`
	Web        string `json:"web"`
	DNS        string `json:"dnsAddr"`
	Upstream   string `json:"upstream"`
	Mode       string `json:"mode"`
	Refresh    int    `json:"refresh"`
	Trial      string `json:"trial"`
	Limit      int    `json:"logLimit"`
}
type config struct {
	Protocols           *protocolConfig `json:",omitempty"`
	Resolver            *resolverConfig `json:",omitempty"`
	Settings            settings
	PasswordHash        string
	DisableUpdateChecks bool
}
type snapshot struct {
	Version  int
	Settings settings
	Policy   json.RawMessage
}
type app struct {
	encrypted protocolSet
	dir       string
	e         *engine.Engine
	started   time.Time
	actual    settings
	service   bool
	restart   chan struct{}
	key       []byte
	mu        sync.Mutex
	cfg       config
	auth      sync.Mutex
	sessions  map[string]session
	limits    map[string]throttle
	cpu       cpuSample
	software  softwareState
}

var bad = errors.New("invalid")
var conflict = errors.New("conflict")

func secret(n int) string      { return hex.EncodeToString(randomBytes(n)) }
func randomBytes(n int) []byte { b := make([]byte, n); rand.Read(b); return b }
func atomicWrite(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".adshield-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return err
	}
	d, err := os.Open(filepath.Dir(path))
	if err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	return nil
}
func (a *app) save(c config) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	if err = atomicWrite(filepath.Join(a.dir, "admin.json"), b); err == nil {
		a.cfg = c
	}
	return err
}
func local(addr netip.Addr) bool {
	addr = addr.Unmap()
	return addr.IsPrivate() || addr.IsLoopback()
}
func address(s string, bind bool) (netip.AddrPort, bool) {
	v, err := netip.ParseAddrPort(s)
	if err != nil || v.Addr().Zone() != "" || v.Port() == 0 || s != v.String() || v.Addr().Is4In6() || v.Addr().IsUnspecified() || v.Addr().IsMulticast() {
		return v, false
	}
	if bind || v.Addr().IsLoopback() {
		return v, local(v.Addr())
	}
	return v, v.Addr().IsGlobalUnicast()
}
func (s settings) valid() bool {
	w, wok := address(s.Web, true)
	d, dok := address(s.DNS, true)
	uok := upstream.Validate(s.Upstream, func(addr string) error {
		if addr == s.Web {
			return bad
		}
		return netguard.ValidateUpstream(addr)
	}) == nil
	t, err := netip.ParseAddr(s.Trial)
	return wok && dok && s.DNS == netguard.IPv4 && s.Web != netguard.IPv6 && uok && w.Port() >= 1024 && d.Port() >= 1024 && w != d &&
		s.Mode == "external" && s.Refresh >= 1 && s.Refresh <= 3600 && s.Limit >= 100 && s.Limit <= 5000 &&
		(s.Trial == "" || err == nil && local(t) && t.Zone() == "" && t.String() == s.Trial && !t.Is4In6())
}
func newApp(dir string, s settings, service bool) (*app, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	a := &app{dir: dir, started: time.Now(), restart: make(chan struct{}, 1), service: service, sessions: map[string]session{}, limits: map[string]throttle{}}
	file := filepath.Join(dir, "admin.json")
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		if !s.valid() {
			return nil, bad
		}
		if err = a.save(config{Settings: s}); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else if json.Unmarshal(raw, &a.cfg) != nil {
		return nil, bad
	}
	if a.cfg.PasswordHash != "" {
		if _, err = bcrypt.Cost([]byte(a.cfg.PasswordHash)); err != nil {
			return nil, bad
		}
	}
	a.cfg.Settings.Web = s.Web
	a.cfg.Settings.DNS = s.DNS
	if a.cfg.Resolver == nil || s.Upstream != "" {
		a.cfg.Settings.Upstream = s.Upstream
	}
	if a.cfg.Resolver != nil && !a.cfg.Resolver.Valid() {
		return nil, bad
	}
	a.cfg.Settings.Mode = "external"
	if !a.cfg.Settings.valid() {
		return nil, bad
	}
	keyFile := filepath.Join(dir, "secret.key")
	a.key, err = os.ReadFile(keyFile)
	if os.IsNotExist(err) {
		a.key = randomBytes(32)
		err = atomicWrite(keyFile, a.key)
	}
	if err != nil || len(a.key) != 32 {
		return nil, errors.New("cannot load local encryption key")
	}
	a.actual = a.cfg.Settings
	// Persist the current schema after a successful load. Deprecated fields,
	// including removed integrations, are not retained in the active file.
	if err = a.save(a.cfg); err != nil {
		return nil, err
	}
	return a, nil
}
func (a *app) backup() snapshot { return snapshot{1, a.cfg.Settings, a.e.Backup()} }
func (a *app) previous() (snapshot, error) {
	var s snapshot
	b, err := os.ReadFile(filepath.Join(a.dir, "previous.json"))
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	return s, err
}
func available(network, addr string) bool {
	if network == "udp" {
		p, err := net.ListenPacket(network, addr)
		if err != nil {
			return false
		}
		p.Close()
		return true
	}
	l, err := net.Listen(network, addr)
	if err != nil {
		return false
	}
	l.Close()
	return true
}
func (a *app) configure(op string, b []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	var req struct {
		settings
		Confirm bool
		Backup  snapshot
	}
	if json.Unmarshal(b, &req) != nil || !req.Confirm {
		return bad
	}
	old := a.backup()
	next := req.Backup
	switch op {
	case "settings":
		next = old
		next.Settings.Refresh = req.Refresh
		next.Settings.Limit = req.Limit
	case "rollback":
		var err error
		if next, err = a.previous(); err != nil {
			return err
		}
	}
	s := next.Settings
	// A web restore cannot modify the administrator's listener or upstream.
	s.Web, s.DNS, s.Upstream, s.Mode = old.Settings.Web, old.Settings.DNS, old.Settings.Upstream, old.Settings.Mode
	if next.Version != 1 || !s.valid() {
		return bad
	}
	prev, err := json.Marshal(old)
	if err != nil {
		return err
	}
	// Keep the last successful rollback point intact until both files commit.
	journal := filepath.Join(a.dir, "pending.json")
	if exists(journal) {
		return conflict
	}
	if err = atomicWrite(journal, prev); err != nil {
		return err
	}
	if op != "settings" {
		if err = a.e.Restore(next.Policy); err != nil {
			_ = os.Remove(journal)
			return bad
		}
	}
	c := a.cfg
	c.Settings = s
	if err = a.save(c); err == nil {
		err = os.Rename(journal, filepath.Join(a.dir, "previous.json"))
	}
	if err != nil {
		if recoverErr := a.recoverSettings(); recoverErr != nil {
			a.e.Log("error", "settings recovery pending")
		}
		return err
	}
	a.e.Configure(s.Trial, s.Limit)
	a.e.Log("config", op)
	return nil
}

// An interrupted restore may have written either file. Reapply the previous
// consistent pair before binding any socket, without replacing credentials.
func (a *app) recoverSettings() error {
	path := filepath.Join(a.dir, "pending.json")
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var prev snapshot
	if json.Unmarshal(b, &prev) != nil || prev.Version != 1 || !prev.Settings.valid() {
		return bad
	}
	if err = a.e.Restore(prev.Policy); err != nil {
		return err
	}
	c := a.cfg
	c.Settings.Refresh, c.Settings.Limit, c.Settings.Trial = prev.Settings.Refresh, prev.Settings.Limit, prev.Settings.Trial
	if err = a.save(c); err != nil {
		return err
	}
	a.e.Configure(c.Settings.Trial, c.Settings.Limit)
	a.e.Log("config", "recovered interrupted update")
	return os.Remove(path)
}
