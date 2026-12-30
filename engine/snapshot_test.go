package engine

import (
	"os"
	"testing"
)

func TestFeedRollbackAfterRestart(t *testing.T) {
	e := fresh(t)
	active := cachedSource(t, e, "one", "ads.example.org")
	p := e.live.Load().clone()
	p.Feeds = []feed{active}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	var older string
	for _, name := range []string{"ads.example.net", "ads.example.cn"} {
		next := cachedSource(t, e, "one", name)
		next.ETag = "newest"
		if !e.cachedSnapshot(active.Digest) {
			t.Fatal("cached snapshot unavailable")
		}
		if err := e.publishSnapshot(next, active.Digest, true, []byte(name)); err != nil {
			t.Fatal(err)
		}
		f := e.live.Load().Feeds[0]
		if f.Digest != next.Digest || f.PreviousDigest != active.Digest {
			t.Fatal("previous snapshot not retained")
		}
		if older != "" && e.cachedSnapshot(older) {
			t.Fatal("extra generations retained")
		}
		older = active.Digest
		active = f
	}
	if err := os.WriteFile(e.path("feed-"+active.Digest+".txt"), []byte("poison.example.org"), 0600); err != nil {
		t.Fatal(err)
	}
	if e.cachedSnapshot(active.Digest) {
		t.Fatal("corrupt cache accepted for conditional update")
	}
	e.Close()
	restarted, err := New(e.dir, "192.0.2.15:53")
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	got := restarted.live.Load()
	f := got.Feeds[0]
	if f.Digest != older || f.PreviousDigest != "" || f.ETag != "" || f.Updated != 0 || !got.decide("ads.example.net", 0).block || got.decide("poison.example.org", 0).block {
		t.Fatal("failed to recover verified previous snapshot", f)
	}
}

func TestFeedFailedCommitKeepsSnapshot(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "one", "ads.example.net")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(e.path("policy.json"), e.path("saved.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(e.path("policy.json"), 0700); err != nil {
		t.Fatal(err)
	}
	next := cachedSource(t, e, "one", "next.example.org")
	if err := e.publishSnapshot(next, p.Feeds[0].Digest, true, []byte("next.example.org")); err == nil {
		t.Fatal("expected commit failure")
	}
	if e.live.Load() != p || !e.cachedSnapshot(p.Feeds[0].Digest) || e.cachedSnapshot(next.Digest) {
		t.Fatal("failure lost current snapshot or retained uncommitted file")
	}
}

func TestVerifiedRollbackAction(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	old := cachedSource(t, e, "one", "old.example.net")
	next := cachedSource(t, e, "one", "next.example.net")
	next.PreviousDigest = old.Digest
	next.ETag, next.Modified = "other", "not valid for old snapshot"
	p.Feeds = []feed{next}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	list := send(t, e, "subscriptions", "{}").(map[string]any)["items"].([]feed)
	if !list[0].CanRollback || list[0].SHA256 != next.Digest || list[0].ETag != "" {
		t.Fatal("missing metadata or validators leaked")
	}
	if _, err := e.Action("subscription", []byte(`{"action":"rollback","id":"one"}`)); err == nil || e.live.Load() != p {
		t.Fatal("unconfirmed rollback")
	}
	send(t, e, "subscription", `{"action":"rollback","id":"one","confirm":true}`)
	restored := e.live.Load()
	f := restored.Feeds[0]
	if f.Digest != old.Digest || f.PreviousDigest != next.Digest || f.Modified != "" || f.ETag != "" || !restored.decide("old.example.net", 1).block || restored.decide("next.example.net", 1).block {
		t.Fatal("wrong generation", f)
	}
	if err := os.WriteFile(e.path("feed-"+next.Digest+".txt"), []byte("tampered.example.net"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Action("subscription", []byte(`{"action":"rollback","id":"one","confirm":true}`)); err == nil || e.live.Load() != restored {
		t.Fatal("bad snapshot changed live policy")
	}
}

func TestCronQueuesEnabledFeedsOnly(t *testing.T) {
	e := &Engine{progress: map[string]string{}, updates: make(chan string, 8)}
	e.live.Store(newPolicy())
	if e.RefreshFeeds() != 1 || e.RefreshFeeds() != 0 || <-e.updates != "hagezi" {
		t.Fatal("refresh policy or deduplication failed")
	}
}
