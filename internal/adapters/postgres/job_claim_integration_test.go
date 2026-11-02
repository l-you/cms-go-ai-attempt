//go:build integration

package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobClaimCommitsAttempt(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(time.Minute)
	require.NoError(t, err)

	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, jobID, lease.Snapshot().JobID.String())
	assert.EqualValues(t, 1, lease.Snapshot().Attempt)
	assert.Equal(t, time.Minute, lease.Snapshot().ExpiresAt.Sub(lease.Snapshot().GrantedAt))

	observer := localeConnection(t)

	var attempts int

	err = observer.QueryRow(t.Context(), "SELECT count(*) FROM job_attempts WHERE job_id = $1", jobID).Scan(&attempts)
	require.NoError(t, err)
	assert.Equal(t, 1, attempts)

	_, found, err = postgres.NewJobClaimer(observer).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestJobClaimConcurrentWorkersOwnOneAttempt(t *testing.T) {
	t.Parallel()

	connection, jobID := committedIdentityJob(t)
	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	type result struct {
		lease jobs.Lease
		found bool
		err   error
	}

	results := make(chan result, 20)
	start := make(chan struct{})

	var workers sync.WaitGroup

	for range cap(results) {
		claimer := postgres.NewJobClaimer(localeConnection(t))

		workers.Go(func() {
			<-start

			lease, found, err := claimer.Claim(ctx, jobs.ProvisionIdentity, duration)
			results <- result{lease: lease, found: found, err: err}
		})
	}

	close(start)
	workers.Wait()
	close(results)

	winners := 0

	for outcome := range results {
		require.NoError(t, outcome.err)

		if outcome.found {
			winners++

			assert.Equal(t, jobID, outcome.lease.Snapshot().JobID.String())
		}
	}

	assert.Equal(t, 1, winners)

	var attempts int

	err = connection.QueryRow(t.Context(), "SELECT count(*) FROM job_attempts WHERE job_id = $1", jobID).Scan(&attempts)
	require.NoError(t, err)
	assert.Equal(t, 1, attempts)
}
