package main

import (
	"adshield/engine"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const version = "0.2.0"

type object = map[string]any
type settings struct {
	Web      string `json:"web"`
	DNS      string `json:"dnsAddr"`
	Upstream string `json:"upstream"`
	Mode     string `json:"mode"`
	Refresh  int    `json:"refresh"`
	Trial    string `json:"trial"`
	Limit    int    `json:"logLimit"`
}
type filters struct {
	Selectors []string `json:"selectors"`
	Patterns  []string `json:"patterns"`
}
type config struct {
	Settings     settings
	PasswordHash string
	BrowserToken string
	Filters      filters
	Models       []model
	Routers      []routerRecord `json:",omitempty"`
}
type snapshot struct {
	Version  int
	Settings settings
	Filters  filters
	Policy   json.RawMessage
}
type app struct {
	lanBind, lanClient string

	dir          string
	e            *engine.Engine
	started      time.Time
	actual       settings
	service      bool
	restart      chan struct{}
	key          []byte
	mu           sync.Mutex
	cfg          config
	auth         sync.Mutex
	sessions     map[string]session
	limits       map[string]throttle
	models       sync.Mutex
	advice       adviceCache // protected by models, never persisted
	diagnostic   chan struct{}
	routerProbe  sync.Mutex
	routerChecks map[string]routerCheck
	cpu          cpuSample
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
func (s settings) canLink() bool {
	return s.Mode == "dnsmasq" && s.Trial == "" &&
		(s.DNS == "127.0.0.1:5354" || s.DNS == "[::1]:5354") &&
		(s.Upstream == "127.0.0.1:53" || s.Upstream == "[::1]:53")
}

func (s settings) valid() bool {
	w, wok := address(s.Web, true)
	d, dok := address(s.DNS, true)
	u, uok := address(s.Upstream, false)
	t, err := netip.ParseAddr(s.Trial)
	return wok && dok && uok && w.Port() >= 1024 && (d.Port() >= 1024 || d.Port() == 53) && w != d && d != u && w != u &&
		!(d.Port() == u.Port() && d.Addr().IsLoopback() && u.Addr().IsLoopback()) &&
		(s.Mode == "dnsmasq" || s.Mode == "adguard" || s.Mode == "external") && s.Refresh >= 1 && s.Refresh <= 3600 && s.Limit >= 100 && s.Limit <= 5000 &&
		(s.Trial == "" || err == nil && local(t) && t.Zone() == "" && t.String() == s.Trial && !t.Is4In6())
}
func (f filters) valid() bool {
	if len(f.Patterns)+len(f.Selectors) > 1000 {
		return false
	}
	for _, list := range [][]string{f.Patterns, f.Selectors} {
		for _, line := range list {
			if strings.TrimSpace(line) == "" || len(line) > 512 || strings.ContainsAny(line, "\x00\r\n{}") {
				return false
			}
		}
	}
	return true
}
func newApp(dir string, s settings, service bool) (*app, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	a := &app{dir: dir, started: time.Now(), restart: make(chan struct{}, 1), service: service, sessions: map[string]session{}, limits: map[string]throttle{}, diagnostic: make(chan struct{}, 1)}
	file := filepath.Join(dir, "admin.json")
	raw, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		if !s.valid() {
			return nil, bad
		}
		// A unique bcrypt salt is generated at installation. No default password is written to disk.
		hash, err := bcrypt.GenerateFromPassword([]byte("password"), 11)
		if err != nil {
			return nil, err
		}
		if err = a.save(config{Settings: s, PasswordHash: string(hash), BrowserToken: secret(32)}); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else if json.Unmarshal(raw, &a.cfg) != nil || !a.cfg.Settings.valid() || len(a.cfg.BrowserToken) != 64 || !a.cfg.Filters.valid() || !validRouters(a.cfg.Routers) {
		return nil, bad
	}
	if _, err = bcrypt.Cost([]byte(a.cfg.PasswordHash)); err != nil {
		return nil, bad
	}
	keyFile := filepath.Join(dir, "secret.key")
	a.key, err = os.ReadFile(keyFile)
	if os.IsNotExist(err) && len(a.cfg.Models) == 0 {
		a.key = randomBytes(32)
		err = atomicWrite(keyFile, a.key)
	}
	if err != nil || len(a.key) != 32 {
		return nil, errors.New("cannot load local encryption key")
	}
	a.actual = a.cfg.Settings
	return a, nil
}
func (a *app) backup() snapshot { return snapshot{1, a.cfg.Settings, a.cfg.Filters, a.e.Backup()} }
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
		next.Settings = req.settings
	case "rollback":
		var err error
		if next, err = a.previous(); err != nil {
			return err
		}
	}
	s := next.Settings
	if a.e.Gateway != nil && (a.e.Gateway() != "" || s.Upstream == "[::1]:5354" || s.Upstream == "127.0.0.1:5354") {
		return conflict
	}
	if a.lanBind != "" && (s.DNS != a.actual.DNS || s.Upstream != a.actual.Upstream ||
		s.Trial != "" && s.Trial != a.lanClient || s.Web == a.lanBind) {
		return conflict
	}
	if next.Version != 1 || !s.valid() || !next.Filters.valid() || s.Upstream == a.actual.DNS || s.Upstream == a.actual.Web {
		return bad
	}
	if s.Web != a.actual.Web && !available("tcp", s.Web) || s.DNS != a.actual.DNS && (!available("udp", s.DNS) || !available("tcp", s.DNS)) {
		return conflict
	}
	if s.Upstream != old.Settings.Upstream && !probe(s.Upstream, 2*time.Second) {
		return conflict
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
	c.Filters = next.Filters
	if err = a.save(c); err == nil {
		err = os.Rename(journal, filepath.Join(a.dir, "previous.json"))
	}
	if err != nil {
		if recoverErr := a.recoverSettings(); recoverErr != nil {
			a.e.Log("error", "settings recovery pending")
		}
		return err
	}
	a.e.SetUpstream(s.Upstream)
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
	if json.Unmarshal(b, &prev) != nil || prev.Version != 1 || !prev.Settings.valid() || !prev.Filters.valid() {
		return bad
	}
	if err = a.e.Restore(prev.Policy); err != nil {
		return err
	}
	c := a.cfg
	c.Settings = prev.Settings
	c.Filters = prev.Filters
	if err = a.save(c); err != nil {
		return err
	}
	a.e.SetUpstream(c.Settings.Upstream)
	a.e.Configure(c.Settings.Trial, c.Settings.Limit)
	a.e.Log("config", "recovered interrupted update")
	return os.Remove(path)
}
