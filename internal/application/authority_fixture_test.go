package application_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type authorityFixture struct {
	actor        identity.User
	target       identity.User
	otherOwner   bool
	replay       bool
	receipt      application.AuthorityReceipt
	transactions int
	locks        []identifier.ID
	ownerChecks  int
	applies      int
	commitError  error
}

func newAuthorityFixture(t *testing.T, actor identity.User, role identity.Role, active bool) *authorityFixture {
	t.Helper()

	targetID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c073990")
	require.NoError(t, err)
	target, err := identity.NewUser(targetID, actor.IdentityID(), actor.Email(), role, active)
	require.NoError(t, err)
	job, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c073991")
	require.NoError(t, err)

	var fixture authorityFixture

	fixture.actor, fixture.target = actor, target
	fixture.receipt = application.AuthorityReceipt{UserID: targetID, JobID: job}

	return &fixture
}

func (fixture *authorityFixture) TransactAuthority(
	_ context.Context, work func(application.AuthorityTransaction) error,
) error {
	fixture.transactions++

	err := work(fixture)
	if err != nil {
		return fmt.Errorf("authority fixture work: %w", err)
	}

	return fixture.commitError
}

func (fixture *authorityFixture) LockUser(_ context.Context, userID identifier.ID) (identity.User, bool, error) {
	fixture.locks = append(fixture.locks, userID)
	if userID == fixture.actor.ID() {
		return fixture.actor, true, nil
	}

	return fixture.target, userID == fixture.target.ID(), nil
}

func (fixture *authorityFixture) FindAuthorityReceipt(
	_ context.Context, _ identifier.ID, _ identity.AuthorityChange,
) (application.AuthorityReceipt, bool, error) {
	return fixture.receipt, fixture.replay, nil
}

func (fixture *authorityFixture) HasOtherActiveOwner(_ context.Context, _ identifier.ID) (bool, error) {
	fixture.ownerChecks++

	return fixture.otherOwner, nil
}

func (fixture *authorityFixture) ApplyAuthorityChange(
	_ context.Context, _ identifier.ID, _ application.AuditContext, _ identity.User, _ identity.AuthorityChange,
) (application.AuthorityReceipt, error) {
	fixture.applies++

	return fixture.receipt, nil
}

func fixtureAuthorityChange(
	t *testing.T, target identifier.ID, operation identity.AuthorityOperation,
) identity.AuthorityChange {
	t.Helper()

	command, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080911")
	require.NoError(t, err)

	if operation == identity.DisableUser {
		request, err := identity.NewDisableUserRequest(command, target)
		require.NoError(t, err)

		return request
	}

	request, err := identity.NewChangeUserRoleRequest(command, target, identity.Editor)
	require.NoError(t, err)

	return request
}
