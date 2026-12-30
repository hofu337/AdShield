package engine

import (
	"net"
	"testing"
	"time"
)

func TestListenerFailureRecovery(t *testing.T) {
	for _, idx := range []int{0, 1} {
		e := fresh(t)
		if err := e.startAt("127.0.0.1:0"); err != nil {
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

func TestDualBindFailureClosesFirstStack(t *testing.T) {
	e := fresh(t)
	busy, err := net.Listen("tcp6", "[::1]:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	if e.startAt("127.0.0.1:0", busy.Addr().String()) == nil || e.Running() || len(e.servers) != 0 || e.listen.IsValid() {
		t.Fatal("partial DNS bind")
	}
	if e.Start("0.0.0.0:5354") == nil {
		t.Fatal("public bind allowed")
	}
}

type panicWriter struct{ clientWriter }

func (panicWriter) RemoteAddr() net.Addr { panic("fixture") }
func TestDNSPanicSignalsSupervisor(t *testing.T) {
	e := fresh(t)
	e.ServeDNS(&panicWriter{}, nil)
	select {
	case <-e.ListenerLost():
	default:
		t.Fatal("no supervised recovery")
	}
}
