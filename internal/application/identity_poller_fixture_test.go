package application_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errPollerPrivate = errors.New("private poll operation details")

type pollFailure struct {
	kind  jobs.Kind
	phase application.JobPollPhase
	cause error
}

type identityPollFixture struct {
	mu         sync.Mutex
	claims     []jobs.Kind
	reconciled []jobs.Kind
	executions []jobs.Lease
	failures   []pollFailure
	claim      func(context.Context, jobs.Kind) (jobs.Lease, bool, error)
	reconcile  func(context.Context, jobs.Kind) (bool, error)
	execute    func(context.Context, jobs.Lease) error
	report     func()
}

func (fixture *identityPollFixture) Claim(
	ctx context.Context, kind jobs.Kind, _ jobs.LeaseDuration,
) (jobs.Lease, bool, error) {
	fixture.mu.Lock()
	fixture.claims = append(fixture.claims, kind)
	fixture.mu.Unlock()

	if fixture.claim != nil {
		return fixture.claim(ctx, kind)
	}

	return jobs.Lease{}, false, nil
}

func (fixture *identityPollFixture) QuarantineExpired(ctx context.Context, kind jobs.Kind) (bool, error) {
	fixture.mu.Lock()
	fixture.reconciled = append(fixture.reconciled, kind)
	fixture.mu.Unlock()

	if fixture.reconcile != nil {
		return fixture.reconcile(ctx, kind)
	}

	return false, nil
}

func (fixture *identityPollFixture) Run(ctx context.Context, lease jobs.Lease) error {
	fixture.mu.Lock()
	fixture.executions = append(fixture.executions, lease)
	fixture.mu.Unlock()

	if fixture.execute != nil {
		return fixture.execute(ctx, lease)
	}

	return nil
}

func (fixture *identityPollFixture) ReportFailure(kind jobs.Kind, phase application.JobPollPhase, cause error) {
	fixture.mu.Lock()
	fixture.failures = append(fixture.failures, pollFailure{kind: kind, phase: phase, cause: cause})
	fixture.mu.Unlock()

	if fixture.report != nil {
		fixture.report()
	}
}

func (fixture *identityPollFixture) options(t *testing.T) application.IdentityPollerOptions {
	t.Helper()

	grant, err := jobs.NewLeaseDuration(90 * time.Millisecond)
	require.NoError(t, err)

	return application.IdentityPollerOptions{
		Claimer: fixture, Expiry: fixture, Runner: fixture, Reporter: fixture, Grant: grant,
		IdleWait: 10 * time.Millisecond, ErrorWait: 40 * time.Millisecond,
		StorageTimeout: 20 * time.Millisecond, ClaimTimeout: 100 * time.Millisecond,
	}
}

func (fixture *identityPollFixture) poller(t *testing.T) *application.IdentityPoller {
	t.Helper()

	poller, err := application.NewIdentityPoller(fixture.options(t))
	require.NoError(t, err)

	return poller
}

func pollFixtureLease(t *testing.T, kind jobs.Kind, ordinal int32) jobs.Lease {
	t.Helper()

	snapshot := newExecutorFixture(t).lease.Snapshot()
	snapshot.Kind, snapshot.Attempt = kind, ordinal
	snapshot.GrantedAt = time.Now()
	snapshot.ExpiresAt = snapshot.GrantedAt.Add(90 * time.Millisecond)
	lease, err := jobs.NewLease(snapshot)
	require.NoError(t, err)

	return lease
}

type pollFixtureSnapshot struct {
	claims     []jobs.Kind
	reconciled []jobs.Kind
	executions []jobs.Lease
	failures   []pollFailure
}

func (fixture *identityPollFixture) snapshot() pollFixtureSnapshot {
	fixture.mu.Lock()
	defer fixture.mu.Unlock()

	return pollFixtureSnapshot{
		claims:     append([]jobs.Kind(nil), fixture.claims...),
		reconciled: append([]jobs.Kind(nil), fixture.reconciled...),
		executions: append([]jobs.Lease(nil), fixture.executions...),
		failures:   append([]pollFailure(nil), fixture.failures...),
	}
}
