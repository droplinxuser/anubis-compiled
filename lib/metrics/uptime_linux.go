package metrics

import (
	"time"

	"golang.org/x/sys/unix"
)

// bootTime asks the clock instead of /proc, which the service can't see.
func bootTime() (time.Time, bool) {
	var ts unix.Timespec
	if err := unix.ClockGettime(unix.CLOCK_BOOTTIME, &ts); err != nil {
		return time.Time{}, false
	}
	return time.Now().Add(-time.Duration(ts.Nano())).Round(time.Second), true
}
