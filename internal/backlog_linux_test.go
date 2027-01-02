package internal

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// More connections than Go's fallback of 128 wait without being refused.
func TestUnixListenerBacklog(t *testing.T) {
	raw, err := os.ReadFile("/proc/sys/net/core/somaxconn")
	if err != nil {
		t.Skip(err)
	}
	if limit, _ := strconv.Atoi(strings.TrimSpace(string(raw))); limit < 400 {
		t.Skipf("somaxconn is %d", limit)
	}
	path := filepath.Join(t.TempDir(), "s")
	plain, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close() //nolint:errcheck
	// What Go does when it cannot read the limit.
	setBacklog(t, plain, 128)
	raiseBacklog(plain)
	for i := range 300 {
		c, err := net.DialTimeout("unix", path, time.Second)
		if err != nil {
			t.Fatalf("connection %d: %v", i+1, err)
		}
		defer c.Close() //nolint:errcheck
	}
}

func setBacklog(t *testing.T, ln net.Listener, n int) {
	t.Helper()
	rc, err := ln.(syscall.Conn).SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	if err := rc.Control(func(fd uintptr) { err = syscall.Listen(int(fd), n) }); err != nil {
		t.Fatal(err)
	}
	if err != nil {
		t.Fatal(err)
	}
}
