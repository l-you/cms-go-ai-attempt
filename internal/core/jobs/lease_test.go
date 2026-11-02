package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobLeaseDurationIsBounded(t *testing.T) {
	t.Parallel()

	for _, value := range []time.Duration{time.Millisecond, 30 * time.Second, time.Minute} {
		duration, err := jobs.NewLeaseDuration(value)
		require.NoError(t, err)
		assert.True(t, duration.Valid())
		assert.EqualValues(t, value/time.Millisecond, duration.Milliseconds())
	}

	for _, value := range []time.Duration{-1, 0, time.Microsecond, time.Minute + time.Millisecond} {
		_, err := jobs.NewLeaseDuration(value)
		require.Error(t, err)
	}

	var missing jobs.LeaseDuration

	assert.False(t, missing.Valid())
}

func TestJobLeaseSnapshotRequiresOwnedFiniteGrant(t *testing.T) {
	t.Parallel()

	jobID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	ownerID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c073980")
	require.NoError(t, err)

	granted := time.Date(2026, time.November, 2, 0, 0, 0, 0, time.UTC)
	snapshot := jobs.LeaseSnapshot{
		JobID: jobID, OwnerID: ownerID, Kind: jobs.ProvisionIdentity, Attempt: 1,
		GrantedAt: granted, ExpiresAt: granted.Add(30 * time.Second),
	}
	lease, err := jobs.NewLease(snapshot)
	require.NoError(t, err)
	assert.Equal(t, snapshot, lease.Snapshot())

	for _, change := range []func(*jobs.LeaseSnapshot){
		func(value *jobs.LeaseSnapshot) { value.Attempt = 0 },
		func(value *jobs.LeaseSnapshot) { value.Kind = 0 },
		func(value *jobs.LeaseSnapshot) { value.ExpiresAt = value.GrantedAt },
		func(value *jobs.LeaseSnapshot) { value.ExpiresAt = value.GrantedAt.Add(61 * time.Second) },
		func(value *jobs.LeaseSnapshot) { value.JobID = identifier.ID{} },
		func(value *jobs.LeaseSnapshot) { value.OwnerID = identifier.ID{} },
		func(value *jobs.LeaseSnapshot) { value.GrantedAt = time.Time{} },
	} {
		altered := snapshot
		change(&altered)
		_, err = jobs.NewLease(altered)
		require.Error(t, err)
	}
}
