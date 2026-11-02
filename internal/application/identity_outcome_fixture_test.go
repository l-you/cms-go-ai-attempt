package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

var errIdentityOutcomePrivate = errors.New("private outcome details")

type identityOutcomeFixture struct {
	result     error
	storageErr error
	granted    bool
	executions int
	failures   int
	unverified int
	retries    int
	class      jobs.FailureClass
	plan       jobs.RetryPlan
	cancel     context.CancelFunc
}

func (fixture *identityOutcomeFixture) Execute(_ context.Context, _ jobs.Lease) error {
	fixture.executions++
	if fixture.cancel != nil {
		fixture.cancel()
	}

	return fixture.result
}

func (fixture *identityOutcomeFixture) Fail(
	_ context.Context, _ jobs.Lease, class jobs.FailureClass,
) (bool, error) {
	fixture.failures++
	fixture.class = class

	return fixture.granted, fixture.storageErr
}

func (fixture *identityOutcomeFixture) FailUnverified(_ context.Context, _ jobs.Lease) (bool, error) {
	fixture.unverified++

	return fixture.granted, fixture.storageErr
}

func (fixture *identityOutcomeFixture) ScheduleRetry(
	_ context.Context, _ jobs.Lease, plan jobs.RetryPlan,
) (bool, error) {
	fixture.retries++
	fixture.plan = plan

	return fixture.granted, fixture.storageErr
}

func (fixture *identityOutcomeFixture) outcomeExecutor(t *testing.T) *application.IdentityOutcomeExecutor {
	t.Helper()

	executor, err := application.NewIdentityOutcomeExecutor(application.IdentityOutcomeExecutorOptions{
		Executor: fixture, Failures: fixture, Unverified: fixture, Retries: fixture,
	})
	require.NoError(t, err)

	return executor
}

type identityOutcomeForeignError struct {
	evidence application.IdentityFailureEvidence
}

func (identityOutcomeForeignError) Error() string { return "untrusted public evidence carrier" }

func (failure identityOutcomeForeignError) Evidence() (application.IdentityFailureEvidence, bool) {
	return failure.evidence, true
}

func foreignOutcomeFailure(kind application.IdentityFailureKind, eligible bool) identityOutcomeForeignError {
	return identityOutcomeForeignError{evidence: application.IdentityFailureEvidence{
		Kind: kind, RetryAfter: 0, RetryAllowed: eligible,
	}}
}
