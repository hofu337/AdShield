package engine

import (
	"testing"
	"time"
)

func TestListenerFailureRecovery(t *testing.T) {
	for _, idx := range []int{0, 1} {
		e := fresh(t)
		e.live.Load().listen = "127.0.0.1:0"
		if err := e.Start(); err != nil {
			t.Fatal(err)
		}
		if err := e.servers[idx].Shutdown(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-e.ListenerLost():
		case <-time.After(time.Second):
			t.Fatalf("silent listener loss on socket %d", idx)
		}
		e.Close()
		select {
		case <-e.ListenerLost():
			t.Fatal("shutdown requested respawn")
		default:
		}
	}
}
