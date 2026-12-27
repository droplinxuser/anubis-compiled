//go:build !linux

package metrics

import "time"

func bootTime() (time.Time, bool) { return time.Time{}, false }
