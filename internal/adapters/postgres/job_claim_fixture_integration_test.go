//go:build integration

package postgres_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
	"github.com/RevoTale/cms-go/internal/load"
)

func committedIdentityJob(t *testing.T) (*pgx.Conn, string) {
	t.Helper()
	require.NoError(t, load.ValidateLocalDatabase(os.Getenv("CMS_TEST_DATABASE_URL")))

	connection := localeConnection(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err := connection.Exec(ctx, "SELECT pg_advisory_lock(763002, 1)")
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		_, unlockErr := connection.Exec(cleanup, "SELECT pg_advisory_unlock(763002, 1)")
		assert.NoError(t, unlockErr)
	})

	jobID := insertIdentityJob(t, connection)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		result, deleteErr := connection.Exec(cleanup, "DELETE FROM jobs WHERE id = $1", jobID)
		assert.NoError(t, deleteErr)
		assert.EqualValues(t, 1, result.RowsAffected())
	})

	return connection, jobID
}

type jobClaimResult struct {
	lease jobs.Lease
	found bool
	err   error
}

func claimJobWave(t *testing.T, duration jobs.LeaseDuration) []jobClaimResult {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	results := make(chan jobClaimResult, 20)
	start := make(chan struct{})

	var workers sync.WaitGroup

	for range cap(results) {
		claimer := postgres.NewJobClaimer(localeConnection(t))

		workers.Go(func() {
			<-start

			lease, found, err := claimer.Claim(ctx, jobs.ProvisionIdentity, duration)
			results <- jobClaimResult{lease: lease, found: found, err: err}
		})
	}

	close(start)
	workers.Wait()
	close(results)

	collected := make([]jobClaimResult, 0, cap(results))
	for outcome := range results {
		collected = append(collected, outcome)
	}

	return collected
}
