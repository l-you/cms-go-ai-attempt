//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorityStorePersistsEffectAndReplaysThroughRestrictedLogin(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		operation identity.AuthorityOperation
		denial    error
		jobCount  int
	}{
		{"disable", identity.DisableUser, application.ErrUnauthenticated, 1},
		{"role", identity.ChangeUserRole, application.ErrForbidden, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			restricted := newAPIRoleFixture(t)
			require.NoError(t, postgres.NewAPIReadiness(restricted.connection).Ready(t.Context()))
			actor := newProvisionStoreFixtureAt(t, restricted.database, restricted.address)
			target := addSecondOwner(t, actor)
			service, err := application.NewAuthorityManagement(postgres.NewAuthorityStore(actor.pool))
			require.NoError(t, err)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			request := newAuthorityTargetRequest(t, test.operation, authorityTargetID)
			receipt, err := service.Change(ctx, actor.scope(ctx, t), request)
			require.NoError(t, err)
			assert.Equal(t, request.TargetID(), receipt.UserID)
			assert.Equal(t, test.jobCount == 1, receipt.JobID.IsV7())
			_, err = target.scope(ctx, t).Require(ctx, identity.ManageUsers)
			require.ErrorIs(t, err, test.denial)

			replay, err := service.Change(ctx, actor.scope(ctx, t), request)
			require.NoError(t, err)
			assert.Equal(t, receipt, replay)

			changed := newAuthorityTargetRequest(t, test.operation, acceptanceActorID)
			conflict, err := service.Change(ctx, actor.scope(ctx, t), changed)
			require.ErrorIs(t, err, application.ErrCommandConflict)
			assert.Zero(t, conflict)
			assertAuthorityLedgerCount(t, restricted.database, 1)

			var jobs int

			err = restricted.database.connection.QueryRow(ctx, "SELECT count(*) FROM jobs").Scan(&jobs)
			require.NoError(t, err)
			assert.Equal(t, test.jobCount, jobs)
		})
	}
}

func newAuthorityTargetRequest(
	t *testing.T, operation identity.AuthorityOperation, target string,
) identity.AuthorityChange {
	t.Helper()

	commandID, err := identifier.Parse(acceptanceCommandID)
	require.NoError(t, err)
	targetID, err := identifier.Parse(target)
	require.NoError(t, err)

	if operation == identity.ChangeUserRole {
		request, roleError := identity.NewChangeUserRoleRequest(commandID, targetID, identity.Editor)
		require.NoError(t, roleError)

		return request
	}

	request, err := identity.NewDisableUserRequest(commandID, targetID)
	require.NoError(t, err)

	return request
}
