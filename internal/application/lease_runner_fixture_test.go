package application_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type leaseRunnerFixture struct {
	calls      atomic.Int32
	executions atomic.Int32
	grant      jobs.LeaseDuration
	lease      jobs.Lease
	work       func(context.Context) error
	heartbeat  func(context.Context, jobs.Lease) (jobs.Lease, bool, error)
}

func newLeaseRunnerFixture(t *testing.T) *leaseRunnerFixture {
	t.Helper()

	snapshot := newExecutorFixture(t).lease.Snapshot()
	now := time.Now()
	snapshot.GrantedAt, snapshot.ExpiresAt = now, now.Add(90*time.Millisecond)
	lease, err := jobs.NewLease(snapshot)
	require.NoError(t, err)
	grant, err := jobs.NewLeaseDuration(90 * time.Millisecond)
	require.NoError(t, err)

	var fixture leaseRunnerFixture

	fixture.lease, fixture.grant = lease, grant

	return &fixture
}

func (fixture *leaseRunnerFixture) Execute(ctx context.Context, _ jobs.Lease) error {
	fixture.executions.Add(1)

	if fixture.work != nil {
		err := fixture.work(ctx)
		if err != nil {
			return fmt.Errorf("execution fixture: %w", err)
		}
	}

	return nil
}

func (fixture *leaseRunnerFixture) Heartbeat(
	ctx context.Context, lease jobs.Lease, _ jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	fixture.calls.Add(1)

	if fixture.heartbeat != nil {
		renewed, found, err := fixture.heartbeat(ctx, lease)
		if err != nil {
			return jobs.Lease{}, false, fmt.Errorf("heartbeat fixture: %w", err)
		}

		return renewed, found, nil
	}

	snapshot := lease.Snapshot()
	checked := time.Now()
	next := checked.Add(time.Duration(fixture.grant.Milliseconds()) * time.Millisecond)

	if next.After(snapshot.ExpiresAt) {
		snapshot.GrantedAt, snapshot.ExpiresAt = checked, next
	}

	renewed, err := jobs.NewLease(snapshot)
	if err != nil {
		return jobs.Lease{}, false, fmt.Errorf("renewal fixture: %w", err)
	}

	return renewed, true, nil
}

func (fixture *leaseRunnerFixture) runner(t *testing.T) *application.LeaseRunner {
	t.Helper()

	runner, err := application.NewLeaseRunner(fixture, fixture, fixture.grant)
	require.NoError(t, err)

	return runner
}
