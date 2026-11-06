package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorityChangeChecksLastOwnerBeforeDisableOrDemotion(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		operation identity.AuthorityOperation
	}{
		{"disable", identity.DisableUser},
		{"demote", identity.ChangeUserRole},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Owner, true)
			store := newAuthorityFixture(t, auth.user, identity.Owner, true)
			store.receipt.UserID = auth.user.ID()

			if test.operation == identity.ChangeUserRole {
				store.receipt.JobID = identifier.ID{}
			}

			request := fixtureAuthorityChange(t, auth.user.ID(), test.operation)
			service, err := application.NewAuthorityManagement(store)
			require.NoError(t, err)
			scope := fixtureScope(ctx, t, auth)
			refused, err := service.Change(ctx, scope, request)
			require.ErrorIs(t, err, application.ErrLastActiveOwner)
			assert.Zero(t, refused)
			assert.Zero(t, store.applies)
			assert.Equal(t, []identifier.ID{auth.user.ID()}, store.locks)
			assert.Equal(t, 1, store.ownerChecks)

			store.otherOwner = true
			receipt, err := service.Change(ctx, scope, request)
			require.NoError(t, err)
			assert.Equal(t, store.receipt, receipt)
			assert.Equal(t, 1, store.applies)
		})
	}
}

func TestAuthorityChangeReplaysBeforeCheckingDisabledTarget(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Owner, true)
	store := newAuthorityFixture(t, auth.user, identity.Editor, false)
	request := fixtureAuthorityChange(t, store.target.ID(), identity.DisableUser)
	service, err := application.NewAuthorityManagement(store)
	require.NoError(t, err)
	scope := fixtureScope(ctx, t, auth)

	_, err = service.Change(ctx, scope, request)
	require.ErrorIs(t, err, application.ErrAuthorityInactive)
	assert.Zero(t, store.applies)
	assert.Zero(t, store.ownerChecks)

	store.replay = true
	store.locks = nil
	receipt, err := service.Change(ctx, scope, request)
	require.NoError(t, err)
	assert.Equal(t, store.receipt, receipt)
	assert.Equal(t, []identifier.ID{auth.user.ID()}, store.locks)
	assert.Zero(t, store.applies)
}

func TestAuthorityChangeRejectsStaleOwnerAndIndeterminateCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Owner, true)
	store := newAuthorityFixture(t, auth.user, identity.Editor, true)
	request := fixtureAuthorityChange(t, store.target.ID(), identity.DisableUser)
	service, err := application.NewAuthorityManagement(store)
	require.NoError(t, err)
	scope := fixtureScope(ctx, t, auth)
	stale, err := identity.NewUser(auth.user.ID(), auth.user.IdentityID(), auth.user.Email(), identity.Editor, true)
	require.NoError(t, err)

	store.actor = stale
	receipt, err := service.Change(ctx, scope, request)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, receipt)
	assert.Equal(t, []identifier.ID{auth.user.ID()}, store.locks)
	assert.Zero(t, store.applies)

	store.actor, store.commitError = auth.user, errPrivateProvision
	receipt, err = service.Change(ctx, scope, request)
	require.ErrorIs(t, err, application.ErrAuthorityUnavailable)
	require.ErrorIs(t, err, errPrivateProvision)
	assert.Zero(t, receipt)
	assert.Equal(t, 1, store.applies)
}
