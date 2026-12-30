package upstream

import (
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func init() {
	fastOpen = func(network, _ string, raw syscall.RawConn) error {
		if !strings.HasPrefix(network, "tcp") {
			return nil
		}
		return raw.Control(func(fd uintptr) {
			// Older kernels and hosts with TFO disabled use normal TCP.
			_ = unix.SetsockoptInt(int(fd), unix.IPPROTO_TCP, unix.TCP_FASTOPEN_CONNECT, 1)
		})
	}
}
