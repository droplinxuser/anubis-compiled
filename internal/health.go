package internal

import "sync"

// ServingStatus is the health of a named service.
//
// uss: a mutex-guarded map instead of grpc/health, so the binary does not
// link gRPC and protobuf for a value only the metrics /healthz reads.
type ServingStatus int

const (
	HealthUnknown ServingStatus = iota
	HealthServing
	HealthNotServing
)

var (
	healthMu sync.RWMutex
	health   = map[string]ServingStatus{}
)

func SetHealth(svc string, status ServingStatus) {
	healthMu.Lock()
	health[svc] = status
	healthMu.Unlock()
}

func GetHealth(svc string) (ServingStatus, bool) {
	healthMu.RLock()
	st, ok := health[svc]
	healthMu.RUnlock()
	if !ok {
		return HealthUnknown, false
	}
	return st, true
}
