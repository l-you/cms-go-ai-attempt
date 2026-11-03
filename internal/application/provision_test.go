package application_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const inactiveProvisionActor = "inactive"

func TestProvisioningOwnerRequiresFreshLockedAuthority(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Owner, true)
	fixture := newProvisionFixture(t, auth.user)
	service, err := application.NewProvisioning(fixture)
	require.NoError(t, err)
	request := ownerProvisionRequest(t)
	receipt, err := service.Provision(ctx, fixtureScope(ctx, t, auth), request)
	require.NoError(t, err)
	assert.Equal(t, fixture.jobID, receipt)
	assert.True(t, fixture.committed)
	assert.Equal(t, 1, fixture.transactions)
	assert.Equal(t, 1, fixture.locks)
	assert.Equal(t, 1, fixture.accepts)
	assert.Equal(t, auth.user.ID(), fixture.actor)
	assert.Equal(t, auth.user.ID(), fixture.lockedActor)
	assert.Equal(t, trustedAuthRequestID, fixture.audit.RequestID)
	assert.Equal(t, request, fixture.request)
}

func TestProvisioningRejectsEditorAndAnonymousBeforeTransaction(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		t.Cleanup(cancel)
		auth := newAuthFixture(t, role, true)
		fixture := newProvisionFixture(t, auth.user)
		service, err := application.NewProvisioning(fixture)
		require.NoError(t, err)
		scope := fixtureScope(ctx, t, auth)
		expected := application.ErrForbidden

		if role == identity.Owner {
			auth.sessionError = application.ErrUnauthenticated
			expected = application.ErrUnauthenticated
		}

		receipt, err := service.Provision(ctx, scope, ownerProvisionRequest(t))
		require.ErrorIs(t, err, expected)
		assert.False(t, receipt.Valid())
		assert.Zero(t, fixture.transactions)
		assert.Zero(t, fixture.accepts)
	}
}

func TestProvisioningRejectsAuthorityChangedAfterAuthentication(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{inactiveProvisionActor, "demoted", "missing", "different actor"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Owner, true)
			fixture := newProvisionFixture(t, auth.user)

			role := identity.Owner
			if scenario == "demoted" {
				role = identity.Editor
			}

			current, err := identity.NewUser(auth.user.ID(), auth.user.IdentityID(), auth.user.Email(),
				role, scenario != inactiveProvisionActor)
			require.NoError(t, err)

			fixture.user, fixture.found = current, scenario != "missing"
			if scenario == "different actor" {
				fixture.user, err = identity.NewUser(fixture.jobID, auth.user.IdentityID(), auth.user.Email(), role, true)
				require.NoError(t, err)
			}

			service, err := application.NewProvisioning(fixture)
			require.NoError(t, err)
			receipt, err := service.Provision(ctx, fixtureScope(ctx, t, auth), ownerProvisionRequest(t))
			require.ErrorIs(t, err, application.ErrForbidden)
			assert.False(t, receipt.Valid())
			assert.Equal(t, 1, fixture.locks)
			assert.Zero(t, fixture.accepts)
			assert.False(t, fixture.committed)
		})
	}
}

func TestProvisioningStorageFailureRedactsAndPreservesCause(t *testing.T) {
	t.Parallel()

	for _, phase := range []string{"begin", "lock", "accept", "commit"} {
		t.Run(phase, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Owner, true)

			fixture := newProvisionFixture(t, auth.user)

			switch phase {
			case "begin":
				fixture.transactionError = errPrivateProvision
			case "lock":
				fixture.lockError = errPrivateProvision
			case "accept":
				fixture.acceptError = errPrivateProvision
			case "commit":
				fixture.commitError = errPrivateProvision
			}

			service, err := application.NewProvisioning(fixture)
			require.NoError(t, err)
			receipt, err := service.Provision(ctx, fixtureScope(ctx, t, auth), ownerProvisionRequest(t))
			require.ErrorIs(t, err, application.ErrProvisionUnavailable)
			require.ErrorIs(t, err, errPrivateProvision)
			assert.False(t, receipt.Valid())
			assert.False(t, fixture.committed)
			assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), errPrivateProvision.Error())
		})
	}
}
