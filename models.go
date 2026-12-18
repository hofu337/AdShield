package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/net/publicsuffix"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"time"
)

type model struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Group    string  `json:"group"`
	URL      string  `json:"url"`
	Key      string  `json:"key"`
	Model    string  `json:"model"`
	Paid     bool    `json:"paid"`
	Enabled  bool    `json:"enabled"`
	Budget   float64 `json:"budget"`
	Currency string  `json:"currency"`
	Cost     float64 `json:"cost"`
	Spent    float64 `json:"spent"`
	Calls    int64   `json:"calls"`
	MS       int64   `json:"ms"`
	Status   string  `json:"status"`
}

func (a *app) crypt() cipher.AEAD {
	c, _ := aes.NewCipher(a.key)
	g, _ := cipher.NewGCM(c)
	return g
}
func (a *app) encrypt(key, id string) string {
	g := a.crypt()
	iv := randomBytes(g.NonceSize())
	return base64.StdEncoding.EncodeToString(g.Seal(iv, iv, []byte(key), []byte(id)))
}
func (a *app) decrypt(m model) (string, error) {
	if m.Key == "" {
		return "", nil
	}
	g := a.crypt()
	b, err := base64.StdEncoding.DecodeString(m.Key)
	n := g.NonceSize()
	if err != nil || len(b) < n {
		return "", bad
	}
	plain, err := g.Open(nil, b[:n], b[n:], []byte(m.ID+m.URL))
	return string(plain), err
}
func (a *app) modelList() object {
	a.mu.Lock()
	defer a.mu.Unlock()
	ms := slices.Clone(a.cfg.Models)
	for i := range ms {
		if ms[i].Key != "" {
			ms[i].Key = "••••••••"
		}
	}
	return object{"items": ms}
}
func (a *app) modelAction(data []byte) (any, error) {
	if !a.models.TryLock() {
		return nil, conflict
	}
	defer a.models.Unlock()
	var req struct {
		model
		Action string
	}
	if json.Unmarshal(data, &req) != nil {
		return nil, bad
	}
	m := req.model
	if req.Action == "test" {
		_, ms, err := a.call(m.ID, nil)
		return object{"ms": ms}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.cfg
	c.Models = slices.Clone(c.Models)
	idx := slices.IndexFunc(c.Models, func(x model) bool { return x.ID == m.ID })
	if idx < 0 && m.ID != "" {
		return nil, bad
	}
	switch req.Action {
	case "delete":
		if idx < 0 {
			return nil, bad
		}
		c.Models = slices.Delete(c.Models, idx, idx+1)
	case "save":
		u, err := url.Parse(m.URL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(m.URL) > 512 ||
			m.Model == "" || m.Name == "" || len(m.Model) > 128 || len(m.Name) > 80 || len(m.Key) > 2048 || strings.ContainsAny(m.Key, "\r\n") ||
			(m.Group != "cn" && m.Group != "global" && m.Group != "opencode") || m.Cost < 0 || m.Cost > 1e6 || m.Budget < 0 || m.Budget > 1e9 || len(m.Currency) > 12 ||
			(m.Paid && m.Enabled && (m.Cost == 0 || m.Budget < m.Cost || m.Currency == "")) {
			return nil, bad
		}
		m.MS = 0
		m.Calls = 0
		m.Spent = 0
		m.Status = "unknown"
		if !m.Enabled {
			m.Status = "off"
		}
		if idx >= 0 {
			old := c.Models[idx]
			if m.Key == "" && old.Key != "" && old.URL != m.URL {
				return nil, bad
			}
			m.Calls = old.Calls
			m.Spent = old.Spent
			if old.Currency != m.Currency && old.Spent > 0 {
				return nil, bad
			}
		} else {
			if len(c.Models) >= 32 {
				return nil, conflict
			}
			m.ID = secret(12)
		}
		if m.Key != "" {
			m.Key = a.encrypt(m.Key, m.ID+m.URL)
		} else if idx >= 0 {
			m.Key = c.Models[idx].Key
		}
		if idx < 0 {
			c.Models = append(c.Models, m)
		} else {
			c.Models[idx] = m
		}
	default:
		return nil, bad
	}
	if err := a.save(c); err != nil {
		return nil, err
	}
	a.e.Log("config", "model "+req.Action+" "+m.ID)
	return nil, nil
}
func publicOnly(network, addr string, _ syscall.RawConn) error {
	v, err := netip.ParseAddrPort(addr)
	ip := v.Addr().Unmap()
	if err != nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) || netip.MustParsePrefix("198.18.0.0/15").Contains(ip) {
		return bad
	}
	return nil
}
func ask(m model, key string, names []string) (string, error) {
	data, _ := json.Marshal(names)
	prompt := "Return exactly OK"
	if len(names) > 0 {
		prompt = "Classify each domain in order as ad, normal, or unknown. Return only a JSON array of those strings, with no commentary. Data: " + string(data)
	}
	b, _ := json.Marshal(object{"model": m.Model, "messages": []object{{"role": "user", "content": prompt}}, "max_tokens": 256})
	req, err := http.NewRequest("POST", m.URL, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	dial := net.Dialer{Timeout: 4 * time.Second, Control: publicOnly}
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true, DialContext: dial.DialContext}, Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var out struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 65536)).Decode(&out) != nil || len(out.Choices) == 0 {
		return "", errors.New("model unavailable")
	}
	answer := strings.TrimSpace(out.Choices[0].Message.Content)
	if len(names) == 0 {
		if !strings.EqualFold(answer, "OK") {
			return "", errors.New("invalid test result")
		}
		return "ok", nil
	}
	var labels []string
	if json.Unmarshal([]byte(answer), &labels) != nil || len(labels) != len(names) {
		return "", errors.New("invalid classification")
	}
	var summary []string
	for i, v := range labels {
		if v != "ad" && v != "normal" && v != "unknown" {
			return "", errors.New("unrecognized label")
		}
		if v != "unknown" {
			summary = append(summary, names[i]+"="+v)
		}
	}
	return fmt.Sprintf("advisory only (%d): %s", len(names), strings.Join(summary, ", ")), nil
}

// Charge the configured estimate before sending, even if the response is lost.
// Hold the model lock but never the DNS or configuration lock during inference.
func (a *app) call(id string, names []string) (string, int64, error) {
	a.mu.Lock()
	c := a.cfg
	c.Models = slices.Clone(c.Models)
	i := slices.IndexFunc(c.Models, func(m model) bool { return m.ID == id })
	if i < 0 {
		a.mu.Unlock()
		return "", 0, bad
	}
	m := c.Models[i]
	if m.Paid && (!m.Enabled || m.Cost <= 0 || m.Spent+m.Cost > m.Budget+1e-10) {
		a.mu.Unlock()
		return "", 0, conflict
	}
	key, err := a.decrypt(m)
	if err != nil {
		a.mu.Unlock()
		return "", 0, err
	}
	if m.Paid {
		m.Spent += m.Cost
	}
	m.Calls++
	c.Models[i] = m
	err = a.save(c)
	a.mu.Unlock()
	if err != nil {
		return "", 0, err
	}
	start := time.Now()
	summary, err := ask(m, key, names)
	m.MS = time.Since(start).Milliseconds()
	m.Status = "ok"
	if err != nil {
		m.Status = "failed"
	}
	a.e.Log("ai", fmt.Sprintf("%s %s %dms", id, m.Status, m.MS))
	a.mu.Lock()
	defer a.mu.Unlock()
	c = a.cfg
	c.Models = slices.Clone(c.Models)
	c.Models[i] = m
	if e := a.save(c); e != nil {
		return "", m.MS, e
	}
	return summary, m.MS, err
}

var adCandidate = regexp.MustCompile(`^(ad|ads|adservice|adserver|adtrack|adclick|tracking|tracker|telemetry|analytics)([0-9]{0,3})$`)

func (a *app) advise(input []string) string {
	if !a.models.TryLock() {
		return ""
	}
	defer a.models.Unlock()
	a.mu.Lock()
	ms := slices.Clone(a.cfg.Models)
	a.mu.Unlock()
	var names []string
	for _, name := range input {
		first, base, _ := strings.Cut(name, ".")
		suffix, icann := publicsuffix.PublicSuffix(name)
		domain, err := publicsuffix.EffectiveTLDPlusOne(name)
		if icann && suffix != "" && err == nil && base == domain && adCandidate.MatchString(first) && len(domain) < 64 {
			names = append(names, name)
		}
		if len(names) == 32 {
			break
		}
	}
	if len(names) == 0 {
		return ""
	}
	tried := 0
	for _, paid := range []bool{false, true} {
		for _, m := range ms {
			if !m.Enabled || m.Paid != paid || tried >= 3 {
				continue
			}
			tried++
			result, _, err := a.call(m.ID, names)
			if err == nil {
				return result
			}
		}
	}
	if tried > 0 {
		return "local analysis only"
	}
	return ""
}
