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

type authorityOutcome struct {
	receipt application.AuthorityReceipt
	err     error
}

func TestAuthorityStoreSerializesCompetingSelfRemovals(t *testing.T) {
	t.Parallel()

	restricted := newAPIRoleFixture(t)
	first := newProvisionStoreFixtureAt(t, restricted.database, restricted.address)
	second := addSecondOwner(t, first)
	service, err := application.NewAuthorityManagement(postgres.NewAuthorityStore(first.pool))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	firstScope := first.scope(ctx, t)
	secondScope := second.scope(ctx, t)
	_, err = firstScope.Require(ctx, identity.ManageUsers)
	require.NoError(t, err)
	_, err = secondScope.Require(ctx, identity.ManageUsers)
	require.NoError(t, err)

	guard, err := first.database.connection.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, guard) })

	_, err = guard.Exec(ctx, "SELECT pg_advisory_xact_lock(763002, 3)")
	require.NoError(t, err)

	disable := newAuthorityTargetRequest(t, identity.DisableUser, acceptanceActorID)
	demote := newAuthorityTargetRequest(t, identity.ChangeUserRole, authorityTargetID)
	results := make(chan authorityOutcome, 2)
	launchAuthorityChange(ctx, service, firstScope, disable, results)
	launchAuthorityChange(ctx, service, secondScope, demote, results)
	waitAuthorityGuards(ctx, t, first, 2)
	require.NoError(t, guard.Commit(ctx))

	var accepted, refused int

	for range 2 {
		select {
		case result := <-results:
			if result.err == nil {
				accepted++

				assert.True(t, result.receipt.UserID.IsV7())
			} else {
				refused++

				require.ErrorIs(t, result.err, application.ErrLastActiveOwner)
				assert.Zero(t, result.receipt)
			}
		case <-ctx.Done():
			require.FailNow(t, "authority transactions did not finish after the guard released")
		}
	}

	assert.Equal(t, 1, accepted)
	assert.Equal(t, 1, refused)
	assertAuthorityLedgerCount(t, first.database, 1)

	var owners int

	err = first.database.connection.QueryRow(ctx,
		"SELECT count(*) FROM cms_users WHERE active AND user_role = 1").Scan(&owners)
	require.NoError(t, err)
	assert.Equal(t, 1, owners)
}

func addSecondOwner(t *testing.T, fixture provisionStoreFixture) provisionStoreFixture {
	t.Helper()

	const external = "b43b83e5-5516-44a1-93c2-d60618d4ebd0"

	_, err := fixture.database.connection.Exec(t.Context(),
		"INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) "+
			"VALUES ($1, $2, 'second@example.test', 1, true)", authorityTargetID, external)
	require.NoError(t, err)
	externalID, err := identifier.Parse(external)
	require.NoError(t, err)
	email, err := identity.ParseEmail("second@example.test")
	require.NoError(t, err)

	fixture.verified = application.VerifiedIdentity{ID: externalID, Email: email}

	return fixture
}

func launchAuthorityChange(
	ctx context.Context, service *application.AuthorityManagement, scope *application.AuthScope,
	request identity.AuthorityChange, results chan<- authorityOutcome,
) {
	go func() {
		receipt, err := service.Change(ctx, scope, request)
		results <- authorityOutcome{receipt: receipt, err: err}
	}()
}

func waitAuthorityGuards(ctx context.Context, t *testing.T, fixture provisionStoreFixture, expected int) {
	t.Helper()

	require.Eventually(t, func() bool {
		var count int

		err := fixture.database.connection.QueryRow(ctx, "SELECT count(*) FROM pg_locks "+
			"WHERE locktype = 'advisory' AND NOT granted AND classid = 763002 AND objid = 3 "+
			"AND database = (SELECT oid FROM pg_database WHERE datname = current_database())").Scan(&count)

		return err == nil && count == expected
	}, 2*time.Second, 5*time.Millisecond, "API transactions must wait on the same guard")
}

func TestAuthorityStoreReadsActorAfterGuardWait(t *testing.T) {
	t.Parallel()

	restricted := newAPIRoleFixture(t)
	actor := newProvisionStoreFixtureAt(t, restricted.database, restricted.address)
	addSecondOwner(t, actor)
	service, err := application.NewAuthorityManagement(postgres.NewAuthorityStore(actor.pool))
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	scope := actor.scope(ctx, t)
	_, err = scope.Require(ctx, identity.ManageUsers)
	require.NoError(t, err)
	guard, err := actor.database.connection.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, guard) })

	_, err = guard.Exec(ctx, "SELECT pg_advisory_xact_lock(763002, 3)")
	require.NoError(t, err)
	_, err = guard.Exec(ctx, "UPDATE cms_users SET user_role = 2 WHERE id = $1", acceptanceActorID)
	require.NoError(t, err)

	request := newAuthorityTargetRequest(t, identity.DisableUser, authorityTargetID)
	results := make(chan authorityOutcome, 1)
	launchAuthorityChange(ctx, service, scope, request, results)
	waitAuthorityGuards(ctx, t, actor, 1)
	require.NoError(t, guard.Commit(ctx))

	select {
	case result := <-results:
		require.ErrorIs(t, result.err, application.ErrForbidden)
		assert.Zero(t, result.receipt)
	case <-ctx.Done():
		require.FailNow(t, "authority transaction did not finish after the guard released")
	}

	actor.assertCounts(t, 0)
}
