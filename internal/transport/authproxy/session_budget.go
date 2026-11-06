package authproxy

import (
	"net/netip"
	"time"
)

// AllowSessionLookup shares the exact whoami bucket with protected API authentication.
func (gateway *Handler) AllowSessionLookup(peer netip.Addr, now time.Time) bool {
	return gateway.limiter.Allow(peer, SessionRead, now)
}

// AllowJobSubmission meters an authenticated command independently of session lookups.
func (gateway *Handler) AllowJobSubmission(peer netip.Addr, now time.Time) bool {
	return gateway.limiter.Allow(peer, JobSubmit, now)
}
