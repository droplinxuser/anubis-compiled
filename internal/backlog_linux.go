package internal

import (
	"net"
	"syscall"
)

// maxBacklog is cut down to net.core.somaxconn by the kernel.
const maxBacklog = 65535

// raiseBacklog lets more connections wait to be accepted.  Go reads the limit
// from /proc/sys, which the systemd unit hides (ProcSubset=pid), and then falls
// back to 128: in a flood nginx's 129th waiting connection was refused, and the
// gate took that for an outage.  listen() on a listening socket only changes
// the limit.  A failure leaves the old limit.
func raiseBacklog(ln net.Listener) {
	sc, ok := ln.(syscall.Conn)
	if !ok {
		return
	}
	rc, err := sc.SyscallConn()
	if err != nil {
		return
	}
	_ = rc.Control(func(fd uintptr) { _ = syscall.Listen(int(fd), maxBacklog) })
}
