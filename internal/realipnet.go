package internal

import (
	"context"
	"net/http"
	"net/netip"
)

// RealIPNetwork (uss) replaces an IPv6 X-Real-IP with its /64 network
// address, the unit the nginx gate counts: a provider assigns a client at
// least a /64, and privacy extensions rotate the address inside it.  The
// pass cookie is bound to X-Real-IP, so it now survives that rotation, and
// the one live challenge per address is one per /64: a client cycling
// through its /64 no longer adds a store entry per request.  IPv4 and
// IPv4-mapped addresses are left as they are.
func RealIPNetwork(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if v := r.Header.Get("X-Real-IP"); v != "" {
			if addr, err := netip.ParseAddr(v); err == nil {
				if addr.Is6() && !addr.Is4In6() {
					if p, err := addr.WithZone("").Prefix(64); err == nil {
						addr = p.Addr()
						r.Header.Set("X-Real-IP", addr.String())
					}
				}
				r = r.WithContext(context.WithValue(r.Context(), realIPKey{}, addr))
			}
		}
		next.ServeHTTP(w, r)
	})
}
