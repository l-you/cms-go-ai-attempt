package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errPrivateProvision = errors.New("synthetic-private-provision-diagnostic")

type provisionFixture struct {
	user             identity.User
	found            bool
	jobID            identifier.ID
	transactionError error
	lockError        error
	acceptError      error
	commitError      error
	lockHook         func()
	acceptHook       func()
	transactions     int
	locks            int
	accepts          int
	committed        bool
	actor            identifier.ID
	lockedActor      identifier.ID
	audit            application.AuditContext
	request          identity.ProvisionRequest
}

func newProvisionFixture(t *testing.T, user identity.User) *provisionFixture {
	t.Helper()

	jobID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c073990")
	require.NoError(t, err)

	var fixture provisionFixture

	fixture.user, fixture.found, fixture.jobID = user, true, jobID

	return &fixture
}

func (fixture *provisionFixture) TransactProvision(
	ctx context.Context, work func(application.ProvisionTransaction) error,
) error {
	fixture.transactions++
	if fixture.transactionError != nil {
		return fixture.transactionError
	}

	err := work(fixture)
	if err != nil {
		return err
	}

	if ctx.Err() != nil {
		return fmt.Errorf("fixture transaction context: %w", ctx.Err())
	}

	if fixture.commitError != nil {
		return fixture.commitError
	}

	fixture.committed = true

	return nil
}

func (fixture *provisionFixture) LockActor(_ context.Context, actor identifier.ID) (identity.User, bool, error) {
	fixture.locks++

	fixture.lockedActor = actor
	if fixture.lockHook != nil {
		fixture.lockHook()
	}

	return fixture.user, fixture.found, fixture.lockError
}

func (fixture *provisionFixture) AcceptProvision(
	_ context.Context, actor identifier.ID, audit application.AuditContext, request identity.ProvisionRequest,
) (identifier.ID, error) {
	fixture.accepts++

	fixture.actor, fixture.audit, fixture.request = actor, audit, request
	if fixture.acceptHook != nil {
		fixture.acceptHook()
	}

	return fixture.jobID, fixture.acceptError
}

func ownerProvisionRequest(t *testing.T) identity.ProvisionRequest {
	t.Helper()

	id, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	request, err := identity.NewProvisionRequest(id, "  New-Editor@Example.Test ", identity.Editor)
	require.NoError(t, err)

	return request
}
