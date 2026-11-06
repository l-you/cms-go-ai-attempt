//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorityStoreRollsBackLocalEffectWhenAuditWriteFails(t *testing.T) {
	t.Parallel()

	restricted := newAPIRoleFixture(t)
	actor := newProvisionStoreFixtureAt(t, restricted.database, restricted.address)
	target := addSecondOwner(t, actor)
	service, err := application.NewAuthorityManagement(postgres.NewAuthorityStore(actor.pool))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	_, err = restricted.database.connection.Exec(ctx,
		"REVOKE INSERT(target_user_id) ON audit_events FROM "+pgx.Identifier{restricted.role}.Sanitize())
	require.NoError(t, err)

	request := newAuthorityTargetRequest(t, identity.DisableUser, authorityTargetID)
	receipt, err := service.Change(ctx, actor.scope(ctx, t), request)
	require.ErrorIs(t, err, application.ErrAuthorityUnavailable)
	requireJobSQLState(t, err, "42501")
	assert.Zero(t, receipt)
	actor.assertCounts(t, 0)

	_, err = target.scope(ctx, t).Require(ctx, identity.ManageUsers)
	require.NoError(t, err)
}
