//go:build !dnscore

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"adshield/engine"
)

func TestPolicyChannels(t *testing.T) {
	dir := t.TempDir()
	e, err := engine.New(filepath.Join(dir, "dns"), "127.0.0.1:53")
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, kind := range channels {
		signed, err := os.ReadFile("policies/" + kind + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if _, err = verifyPolicy(kind, signed); err != nil {
			t.Fatal("invalid shipped policy", kind, err)
		}
		if err = installPolicy(dir, kind, signed, false); err != nil {
			t.Fatal(err)
		}
		if err = installPolicy(dir, kind, signed, false); err != nil {
			t.Fatal("not idempotent")
		}
		corrupt := bytes.Replace(signed, []byte("revision\":1"), []byte("revision\":2"), 1)
		if installPolicy(dir, kind, corrupt, false) == nil {
			t.Fatal("modified policy accepted")
		}
		other := "recognition"
		if kind == other {
			other = "ai"
		}
		if installPolicy(dir, other, signed, false) == nil {
			t.Fatal("accepted wrong channel")
		}
		b, err := readPolicy(policyPath(dir, kind))
		if err != nil || !bytes.Equal(b, signed) {
			t.Fatal("lost previous good policy")
		}
		stop := monitorPolicies(dir, e)
		stop()
		if err = changePolicy(dir, kind, true); err != nil {
			t.Fatal(err)
		}
		if _, err = os.Stat(policyPath(dir, kind)); !os.IsNotExist(err) {
			t.Fatal("rollback to defaults failed")
		}
	}
	if changePolicy(dir, "../../untrusted", false) == nil {
		t.Fatal("unsafe input accepted")
	}
}
