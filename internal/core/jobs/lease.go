package jobs

import (
	"errors"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errLease = errors.New("invalid job lease")

// LeaseDuration bounds each grant or heartbeat to whole milliseconds, at most one minute.
type LeaseDuration struct{ milliseconds int32 }

// NewLeaseDuration rejects zero, fractional milliseconds and grants beyond the storage bound.
func NewLeaseDuration(value time.Duration) (LeaseDuration, error) {
	if value < time.Millisecond || value > time.Minute || value%time.Millisecond != 0 {
		return LeaseDuration{}, errLease
	}

	return LeaseDuration{milliseconds: int32(value / time.Millisecond)}, nil
}

// Valid distinguishes a constructed bound from the zero value.
func (duration LeaseDuration) Valid() bool {
	return duration.milliseconds >= 1 && duration.milliseconds <= 60000
}

// Milliseconds reveals the validated SQL interval input.
func (duration LeaseDuration) Milliseconds() int32 { return duration.milliseconds }

// LeaseSnapshot contains persisted fencing facts; GrantedAt is the latest grant, not attempt start.
type LeaseSnapshot struct {
	JobID     identifier.ID
	OwnerID   identifier.ID
	GrantedAt time.Time
	ExpiresAt time.Time
	Attempt   int32
	Kind      Kind
}

// Lease holds validated immutable-by-value claim facts. Possession does not bypass database fences.
type Lease struct{ snapshot LeaseSnapshot }

// NewLease checks identifiers, ordinal and the bounded persisted grant.
func NewLease(snapshot LeaseSnapshot) (Lease, error) {
	if !snapshot.JobID.IsV7() || !snapshot.OwnerID.IsV7() || !snapshot.Kind.Valid() || snapshot.Attempt <= 0 {
		return Lease{}, errLease
	}

	if snapshot.GrantedAt.IsZero() || snapshot.ExpiresAt.IsZero() {
		return Lease{}, errLease
	}

	_, err := NewLeaseDuration(snapshot.ExpiresAt.Sub(snapshot.GrantedAt))
	if err != nil {
		return Lease{}, errLease
	}

	return Lease{snapshot: snapshot}, nil
}

// Snapshot returns copied facts, never a mutable reference to a worker's ownership.
func (lease Lease) Snapshot() LeaseSnapshot { return lease.snapshot }
