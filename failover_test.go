package main

import "testing"

func TestNativeServerAndRelayScope(t *testing.T) {
	for _, s := range []string{"127.0.0.1", "::1#5354", "invalid", "192.0.2.1#0", "192.0.2.1#99\nserver=192.0.2.2", "192.0.2.1#65536"} {
		if _, err := nativeServer(s); err == nil {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"192.0.2.1", "2001:db8::1#53"} {
		if _, err := nativeServer(s); err != nil {
			t.Fatal(err)
		}
	}
	if usesRelay([]string{"dnsmasq", "--servers-file=" + relayServers + ".other"}) || !usesRelay([]string{"dnsmasq", "--servers-file=" + relayServers}) {
		t.Fatal("wrong service selected")
	}
}
