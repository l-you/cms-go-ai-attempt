//go:build integration

package ory_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityWorkerRoleSettlesKnownAndUncertainFailures(t *testing.T) {
	t.Parallel()

	for _, uncertain := range []bool{false, true} {
		name := "known no effect"
		if uncertain {
			name = "accepted reply lost"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			runPrivateWorkerFailure(t, uncertain)
		})
	}
}

func runPrivateWorkerFailure(t *testing.T, uncertain bool) {
	t.Helper()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	work := queuePollProvision(t, fixture)
	origin, _ := nativeAdmissionOrigin(t, fixture.adminURL, http.StatusBadRequest)
	expectedState, expectedClass := jobs.Failed, jobs.KnownFailure

	if uncertain {
		origin, _ = nativeReplyLossOrigin(t, fixture.adminURL, false)
		expectedState, expectedClass = jobs.OutcomeUnknown, jobs.UncertainEffect
	}

	polling := nativePoller(t, origin)
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)

	completed := make(chan error, 1)
	go func() { completed <- polling.poller.Run(ctx) }()

	defer stopNativePoller(t, cancel, completed)

	waitPollState(t, fixture, work.id, expectedState)

	var (
		state, outcome, class, attemptClass int16
		exact                               bool
	)

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT job.job_state, attempt.outcome, job.error_class, attempt.error_class, "+
			"job.attempt_count = 1 AND job.lease_owner IS NULL AND job.finished_at = attempt.finished_at "+
			"AND attempt.finished_at < attempt.lease_expires_at AND attempt.dispatched_at IS NOT NULL "+
			"FROM jobs job JOIN job_attempts attempt ON attempt.job_id = job.id WHERE job.id = $1", work.id).
		Scan(&state, &outcome, &class, &attemptClass, &exact)
	require.NoError(t, err)
	assert.EqualValues(t, expectedState, state)
	assert.Equal(t, state, outcome)
	assert.EqualValues(t, expectedClass, class)
	assert.Equal(t, class, attemptClass)
	assert.True(t, exact)
	assert.Zero(t, polling.failures.count.Load())
}
