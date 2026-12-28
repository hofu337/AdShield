//go:build !dnscore

package main

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"adshield/engine"
)

// Data-only policy channels. Neither file can specify code, external service
// addresses, API keys, prices, or a permission to contact a model.
//
//go:embed packaging/openwrt/adshield-r4.pem
var policyPEM []byte

type policyData struct {
	Channel  string   `json:"channel"`
	Schema   int      `json:"schema"`
	Revision uint64   `json:"revision"`
	Labels   []string `json:"labels,omitempty"`
	Batch    int      `json:"batch,omitempty"`
}

const policyLimit = 16384

var channels = []string{"recognition", "ai"}

func verifyPolicy(kind string, b []byte) (policyData, error) {
	var env struct {
		Payload   json.RawMessage
		Signature []byte
	}
	var data policyData
	if !slices.Contains(channels, kind) || len(b) > policyLimit || json.Unmarshal(b, &env) != nil {
		return data, bad
	}
	key, _ := pem.Decode(policyPEM)
	if key == nil {
		return data, bad
	}
	pub, err := x509.ParsePKIXPublicKey(key.Bytes)
	rsaKey, ok := pub.(*rsa.PublicKey)
	digest := sha256.Sum256(env.Payload)
	if err != nil || !ok || rsa.VerifyPKCS1v15(rsaKey, crypto.SHA256, digest[:], env.Signature) != nil {
		return data, bad
	}
	decoder := json.NewDecoder(bytes.NewReader(env.Payload))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&data) != nil || data.Channel != kind || data.Schema != 1 || data.Revision == 0 {
		return data, bad
	}
	if kind == "ai" {
		if data.Batch < 1 || data.Batch > 32 || len(data.Labels) != 0 {
			return data, bad
		}
	} else {
		if data.Batch != 0 || len(data.Labels) == 0 || len(data.Labels) > 128 {
			return data, bad
		}
		for i, label := range data.Labels {
			if !strings.HasPrefix(label, "ad") || len(label) < 4 || len(label) > 24 || strings.Trim(label, "abcdefghijklmnopqrstuvwxyz0123456789") != "" || i > 0 && label <= data.Labels[i-1] {
				return data, bad
			}
		}
	}
	return data, nil
}

func readPolicy(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > policyLimit {
		return nil, bad
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, policyLimit+1))
}

func writePolicy(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".policy-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(b); err == nil {
		err = f.Chmod(0644)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func policyPath(dir, kind string) string { return filepath.Join(dir, "policy-"+kind+".json") }

func installPolicy(dir, kind string, b []byte, rollback bool) error {
	data, err := verifyPolicy(kind, b)
	if err != nil {
		return err
	}
	path := policyPath(dir, kind)
	old, err := readPolicy(path)
	if err == nil {
		current, err := verifyPolicy(kind, old)
		if err != nil {
			return err
		}
		if bytes.Equal(old, b) {
			return nil
		}
		if !rollback && current.Revision >= data.Revision {
			return bad
		}
		if !rollback {
			if err = writePolicy(path+".previous", old); err != nil {
				return err
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	return writePolicy(path, b)
}

func changePolicy(dir, kind string, rollback bool) error {
	if !slices.Contains(channels, kind) {
		return bad
	}
	if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
		return bad
	}
	path := policyPath(dir, kind)
	lock := path + ".lock"
	if err := os.Mkdir(lock, 0700); err != nil {
		return err
	}
	defer os.Remove(lock)
	if rollback {
		b, err := readPolicy(path + ".previous")
		if os.IsNotExist(err) {
			// The first installation has the compiled defaults as its predecessor.
			if _, err := readPolicy(path); err != nil {
				return err
			}
			return os.Remove(path)
		}
		if err != nil {
			return err
		}
		return installPolicy(dir, kind, b, true)
	}
	c := http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := c.Get("https://raw.githubusercontent.com/hofu337/AdShield/main/policies/" + kind + ".json")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, policyLimit+1))
	if err != nil {
		return err
	}
	return installPolicy(dir, kind, b, false)
}

// Reload verified policy changes independently of DNS and subscription I/O.
func monitorPolicies(dir string, e *engine.Engine) func() {
	seen := map[string][32]byte{}
	refresh := func() {
		for _, kind := range channels {
			b, err := readPolicy(policyPath(dir, kind))
			if os.IsNotExist(err) {
				if _, ok := seen[kind]; ok {
					delete(seen, kind)
					e.SetPolicyData(kind, nil, 0)
				}
				continue
			}
			if err != nil {
				continue
			}
			h := sha256.Sum256(b)
			if h == seen[kind] {
				continue
			}
			data, err := verifyPolicy(kind, b)
			if err != nil {
				continue
			}
			seen[kind] = h
			e.SetPolicyData(kind, data.Labels, data.Batch)
			e.Log("config", fmt.Sprintf("policy %s revision %d", kind, data.Revision))
		}
	}
	refresh()
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				refresh()
			}
		}
	}()
	return func() { close(stop); <-done }
}
