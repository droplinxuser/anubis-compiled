//go:build !linux

package internal

import "net"

func raiseBacklog(net.Listener) {}
