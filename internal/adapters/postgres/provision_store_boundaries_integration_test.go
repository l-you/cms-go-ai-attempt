//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestProvisionStoreClientKeyIsScopedByActor(t *testing.T) {
	t.Parallel()

	fixture := newProvisionStoreFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	second := fixture
	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080913")
	require.NoError(t, err)

	second.verified.ID = external

	second.verified.Email, err = identity.ParseEmail("second@example.test")
	require.NoError(t, err)
	secondID, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	_, err = fixture.database.connection.Exec(ctx,
		"INSERT INTO cms_users(id, ory_identity_id, email, user_role, active) VALUES($1, $2, $3, 1, true)",
		secondID.String(), second.verified.ID.String(), second.verified.Email.String())
	require.NoError(t, err)

	firstRequest := provisionStoreRequest(t, acceptanceCommandID, "first-target@example.test", identity.Editor)
	secondRequest := provisionStoreRequest(t, acceptanceCommandID, "second-target@example.test", identity.Editor)
	first, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), firstRequest)
	require.NoError(t, err)
	other, err := second.service.Provision(ctx, second.scope(ctx, t), secondRequest)
	require.NoError(t, err)
	require.True(t, first.IsV7())
	require.True(t, other.IsV7())
	assert.NotEqual(t, first, other)
	replayed, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), firstRequest)
	require.NoError(t, err)
	assert.Equal(t, first, replayed)
	replayed, err = second.service.Provision(ctx, second.scope(ctx, t), secondRequest)
	require.NoError(t, err)
	assert.Equal(t, other, replayed)
	fixture.assertCounts(t, 2)
}

func TestProvisionStoreSQLAuditFailureRollsBackAndRedacts(t *testing.T) {
	t.Parallel()

	fixture := newProvisionStoreFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	actor, err := identifier.Parse(acceptanceActorID)
	require.NoError(t, err)
	request := provisionStoreRequest(t, acceptanceCommandID, "private-fixture@example.test", identity.Owner)

	err = fixture.store.TransactProvision(ctx, func(transaction application.ProvisionTransaction) error {
		_, found, failure := transaction.LockActor(ctx, actor)
		require.NoError(t, failure)
		require.True(t, found)

		receipt, failure := transaction.AcceptProvision(ctx, actor,
			application.AuditContext{RequestID: "invalid\nrequest"}, request)
		require.False(t, receipt.Valid())

		return fmt.Errorf("owned acceptance failure: %w", failure)
	})
	require.Error(t, err)

	var databaseError *pgconn.PgError

	require.ErrorAs(t, err, &databaseError)
	assert.Equal(t, "23514", databaseError.Code)

	formatted := fmt.Sprintf("%v / %+v / %#v", err, err, err)
	assert.NotContains(t, formatted, request.Email().String())
	assert.NotContains(t, formatted, acceptanceCommandID)
	assert.NotContains(t, formatted, "invalid\nrequest")
	fixture.assertCounts(t, 0)
}
