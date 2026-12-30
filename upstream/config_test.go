package upstream

import (
	"errors"
	"net/netip"
	"strings"
	"testing"
)

func permitTestAddr(string) error { return nil }
func TestTargetValidation(t *testing.T) {
	const valid = "8.8.8.8, tls://resolver.test#2606:4700::1111, https://dns.test/dns-query#1.1.1.1, https://[2606:4700::1111]"
	got, err := targets(valid, permitTestAddr)
	if err != nil || len(got) != 4 {
		t.Fatal(got, err)
	}
	if got[0].addr != "8.8.8.8:53" || got[1].addr != "[2606:4700::1111]:853" || got[2].httpsURL != "https://dns.test/dns-query" || got[3].serverName != "2606:4700::1111" {
		t.Fatal(got)
	}
	deny := errors.New("blocked")
	for _, s := range strings.Split(valid, ",") {
		if !errors.Is(Validate(s, func(string) error { return deny }), deny) || Validate(s, nil) == nil {
			t.Fatal(s)
		}
	}
	if Validate("", nil) != nil {
		t.Fatal("empty config should disable forwarding")
	}
	for _, s := range []string{"8.8.8.8,", "tls://name.test", "tls://name.test:0#1.1.1.1", "http://8.8.8.8", "https://user:pass@resolver.test#8.8.8.8", "https://name.test?query=private#8.8.8.8", "tls://8.8.8.8/invalid", "tls://8.8.8.8#1.1.1.1", "0.0.0.0", "224.0.0.1", "[::ffff:10.1.2.3]:1", "[8.8.8.8/24]@1.1.1.1,8.8.8.8", "[8.8.0.0/16]@1.1.1.1", "[8.8.8.0/24]@1.1.1.1,invalid", strings.Repeat("8.8.8.8,", 8) + "1.1.1.1"} {
		if Validate(s, permitTestAddr) == nil {
			t.Errorf("accepted invalid endpoint %s", s)
		}
	}
}
func TestSubnetMatch(t *testing.T) {
	got, err := targets("[8.0.0.0/8|8.8.0.0/16|2606:4700::/32]@1.1.1.1,8.8.8.8", permitTestAddr)
	if err != nil {
		t.Fatal(err)
	}
	for s, want := range map[string]int{"8.8.8.0/24": 16, "8.8.0.0/14": 8, "1.1.1.0/24": -1, "2606:4700::/56": 32} {
		p := netip.MustParsePrefix(s)
		if got[0].match(p) != want || got[1].match(p) != 0 {
			t.Error(s)
		}
	}
	if got[0].match(netip.Prefix{}) != -1 {
		t.Fatal("region chosen without ECS")
	}
}
