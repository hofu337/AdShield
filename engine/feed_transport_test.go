package engine

import (
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestTrustedMirrorEndpoints(t *testing.T) {
	for _, tier := range hgzTiers {
		mirror := strings.Replace(tier.url, hgzBase, hgzCDN, 1)
		if !trustedMirror(mirror) || trustedMirror(mirror+"?private") || trustedMirror(mirror+"/file") {
			t.Fatal(mirror)
		}
	}
	if reason := feedFailure(&url.Error{Op: "GET", URL: "https://example.com/private", Err: &net.DNSError{Err: "private"}}); strings.Contains(reason, "private") || !strings.Contains(reason, "DNS") {
		t.Fatal(reason)
	}
}
func TestFeedFailureKeepsGeneration(t *testing.T) {
	e := fresh(t)
	p := e.live.Load().clone()
	p.Feeds = []feed{cachedSource(t, e, "previous", "ads.example.org")}
	if err := e.commit(p); err != nil {
		t.Fatal(err)
	}
	f := p.Feeds[0]
	err := e.acceptResponse(f, tierForURL(f.URL), nil, &http.Response{StatusCode: 404}, true)
	if feedFailure(err) != "HTTP 404" || e.live.Load() != p || !p.decide("ads.example.org", 1).block {
		t.Fatal(err)
	}
	e.mu.Lock()
	e.retries[f.ID] = retryState{next: time.Now().Add(time.Minute), reason: feedFailure(err)}
	e.progress[f.ID] = "failed"
	e.mu.Unlock()
	status := e.subscriptions().(map[string]any)["items"].([]feed)[0]
	if status.Reason != "HTTP 404" || status.RetryAt == 0 || status.Count != 1 {
		t.Fatal(status)
	}
}
