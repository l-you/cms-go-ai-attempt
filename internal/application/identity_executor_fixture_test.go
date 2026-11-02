package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type executorFixture struct {
	command       jobs.IdentityCommand
	lease         jobs.Lease
	remote        identifier.ID
	readFound     bool
	dispatched    bool
	applied       bool
	completed     bool
	targetFound   bool
	findResults   []bool
	readErr       error
	findErr       error
	createErr     error
	dispatchErr   error
	applyErr      error
	completeErr   error
	deactivateErr error
	reads         int
	finds         int
	creates       int
	effects       int
	applications  int
	completions   int
}

func newExecutorFixture(t *testing.T) *executorFixture {
	t.Helper()

	fixtureID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)
	command, err := jobs.NewProvisionIdentityCommand(jobs.ProvisionIdentityInput{
		CommandID: fixtureID, Email: email, Role: identity.Editor,
	})
	require.NoError(t, err)

	granted := time.Date(2026, time.November, 2, 0, 0, 0, 0, time.UTC)
	lease, err := jobs.NewLease(jobs.LeaseSnapshot{
		JobID: fixtureID, OwnerID: fixtureID, GrantedAt: granted, ExpiresAt: granted.Add(time.Second),
		Attempt: 1, Kind: jobs.ProvisionIdentity,
	})
	require.NoError(t, err)

	var fixture executorFixture

	fixture.command, fixture.lease, fixture.remote = command, lease, fixtureID
	fixture.readFound, fixture.dispatched, fixture.applied = true, true, true
	fixture.completed, fixture.targetFound = true, true
	fixture.findResults = []bool{false}

	return &fixture
}

func (fixture *executorFixture) ReadIdentity(_ context.Context, _ jobs.Lease) (jobs.IdentityCommand, bool, error) {
	fixture.reads++

	return fixture.command, fixture.readFound, fixture.readErr
}

func (fixture *executorFixture) MarkDispatched(_ context.Context, _ jobs.Lease) (bool, error) {
	return fixture.dispatched, fixture.dispatchErr
}

func (fixture *executorFixture) Find(
	_ context.Context, _ identifier.ID, _ identity.Email,
) (identifier.ID, bool, error) {
	index := min(fixture.finds, len(fixture.findResults)-1)
	fixture.finds++

	return fixture.remote, fixture.findResults[index], fixture.findErr
}

func (fixture *executorFixture) Create(_ context.Context, _ identifier.ID, _ identity.Email) (identifier.ID, error) {
	fixture.creates++

	return fixture.remote, fixture.createErr
}

func (fixture *executorFixture) Deactivate(_ context.Context, _ identifier.ID) (bool, error) {
	fixture.effects++

	return fixture.targetFound, fixture.deactivateErr
}

func (fixture *executorFixture) ApplyProvision(
	_ context.Context, _ jobs.Lease, _ jobs.ProvisionIdentityInput, _ identifier.ID,
) (bool, error) {
	fixture.applications++

	return fixture.applied, fixture.applyErr
}

func (fixture *executorFixture) Succeed(_ context.Context, _ jobs.Lease) (bool, error) {
	fixture.completions++

	return fixture.completed, fixture.completeErr
}

func (fixture *executorFixture) executor(t *testing.T) *application.IdentityExecutor {
	t.Helper()

	executor, err := application.NewIdentityExecutor(application.IdentityExecutorOptions{
		Reader: fixture, Dispatcher: fixture, Directory: fixture, Results: fixture, Completer: fixture,
	})
	require.NoError(t, err)

	return executor
}
