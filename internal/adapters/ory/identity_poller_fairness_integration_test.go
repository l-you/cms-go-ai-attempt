//go:build integration

package ory_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityPollerNativeProvisionBacklogDoesNotStarveDeactivation(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	first := queuePollProvision(t, fixture)
	second := queuePollProvision(t, fixture)
	account := fixture.createPasswordIdentity(t)
	fixture.createLocalMapping(t, account)
	_, err := fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET active = false WHERE ory_identity_id = $1", account.id)
	require.NoError(t, err)
	disable := queuePollDeactivation(t, fixture, account.id)
	polling := nativePoller(t, fixture.adminURL)

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)

	completed := make(chan error, 1)

	go func() { completed <- polling.poller.Run(ctx) }()

	defer stopNativePoller(t, cancel, completed)

	waitPollState(t, fixture, disable, jobs.Succeeded)
	waitPollState(t, fixture, second.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, first, 1)
	assertPollProvisioned(t, fixture, second, 1)

	var serialAndFair bool

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT first.finished_at <= disabled.started_at AND disabled.finished_at <= second.started_at "+
			"AND first.outcome = 3 AND disabled.outcome = 3 AND second.outcome = 3 "+
			"FROM job_attempts first CROSS JOIN job_attempts disabled CROSS JOIN job_attempts second "+
			"WHERE first.job_id = $1 AND disabled.job_id = $2 AND second.job_id = $3", first.id, disable, second.id).
		Scan(&serialAndFair)
	require.NoError(t, err)
	assert.True(t, serialAndFair, "one active claim and kind rotation must precede a second provision")
	assert.Zero(t, polling.failures.count.Load())
}
