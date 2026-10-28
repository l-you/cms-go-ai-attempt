//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const userFixtureSQL = `INSERT INTO public.cms_users (id, ory_identity_id, email, user_role, active)
 VALUES ('017f22e2-79b0-7cc3-98c4-dc0c0c07398f', '880052ae-d32c-4b56-b82d-0dc711080910',
 'editor@example.test', 2, true)`

func TestIdentityMappingSchema(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
}

func TestIdentityMappingConstraints(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		sql  string
		code string
	}{
		{name: "nil CMS ID", sql: `UPDATE cms_users SET id = '00000000-0000-0000-0000-000000000000'`, code: "23514"},
		{name: "v4 CMS ID", sql: `UPDATE cms_users SET id = '880052ae-d32c-4b56-b82d-0dc711080910'`, code: "23514"},
		{name: "invalid variant", sql: `UPDATE cms_users SET id = '017f22e2-79b0-7cc3-d8c4-dc0c0c07398f'`, code: "23514"},
		{name: "nil Ory ID", sql: `UPDATE cms_users SET ory_identity_id = '00000000-0000-0000-0000-000000000000'`,
			code: "23514"},
		{name: "invalid Ory variant", sql: `UPDATE cms_users SET ory_identity_id = '880052ae-d32c-4b56-f82d-0dc711080910'`,
			code: "23514"},
		{name: "zero role", sql: `UPDATE cms_users SET user_role = 0`, code: "23514"},
		{name: "unknown role", sql: `UPDATE cms_users SET user_role = 3`, code: "23514"},
		{name: "missing email", sql: `UPDATE cms_users SET email = NULL`, code: "23502"},
		{name: "empty email", sql: `UPDATE cms_users SET email = ''`, code: "23514"},
		{name: "uppercase email", sql: `UPDATE cms_users SET email = 'EDITOR@example.test'`, code: "23514"},
		{name: "untrimmed email", sql: `UPDATE cms_users SET email = ' editor@example.test'`, code: "23514"},
		{name: "malformed email", sql: `UPDATE cms_users SET email = 'editor@@example.test'`, code: "23514"},
		{name: "long email", sql: `UPDATE cms_users SET email = repeat('a', 255) || '@example.test'`, code: "23514"},
		{name: "time inversion", sql: `UPDATE cms_users SET updated_at = created_at - interval '1 second'`, code: "23514"},
		{name: "infinite time", sql: `UPDATE cms_users SET updated_at = 'infinity'`, code: "23514"},
		{name: "duplicate email", sql: `INSERT INTO cms_users (id, ory_identity_id, email, user_role, active)
   SELECT '017f22e2-79b0-7cc3-98c4-dc0c0c073990', '880052ae-d32c-4b56-b82d-0dc711080911',
   email, 1, true FROM cms_users`, code: "23505"},
		{name: "duplicate Ory ID", sql: `INSERT INTO cms_users (id, ory_identity_id, email, user_role, active)
   SELECT '017f22e2-79b0-7cc3-98c4-dc0c0c073990', ory_identity_id,
   'owner@example.test', 1, true FROM cms_users`, code: "23505"},
	}
	for _, item := range cases {
		t.Run(item.name, func(t *testing.T) {
			t.Parallel()

			transaction := localeTransaction(t)
			_, err := transaction.Exec(t.Context(), userFixtureSQL)
			require.NoError(t, err)
			_, err = transaction.Exec(t.Context(), item.sql)
			require.Error(t, err)

			var databaseError *pgconn.PgError

			require.ErrorAs(t, err, &databaseError)
			assert.Equal(t, item.code, databaseError.Code)
		})
	}
}

func TestIdentityMappingLookup(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	externalID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)

	reader := postgres.NewUserReader(transaction)
	user, found, err := reader.Find(t.Context(), externalID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, "017f22e2-79b0-7cc3-98c4-dc0c0c07398f", user.ID().String())
	assert.Equal(t, externalID, user.IdentityID())
	assert.Equal(t, "editor@example.test", user.Email().String())
	assert.Equal(t, identity.Editor, user.Role())
	assert.True(t, user.Active())
	_, err = transaction.Exec(t.Context(), "UPDATE cms_users SET active = false, user_role = 1")
	require.NoError(t, err)
	user, found, err = reader.Find(t.Context(), externalID)
	require.NoError(t, err)
	require.True(t, found)
	assert.False(t, user.Active(), "adapter preserves local disablement; application must deny authentication")
	assert.Equal(t, identity.Owner, user.Role())

	missingID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080911")
	require.NoError(t, err)
	_, found, err = reader.Find(t.Context(), missingID)
	require.NoError(t, err)
	assert.False(t, found)
}

func TestIdentityMappingLookupFailure(t *testing.T) {
	t.Parallel()

	reader := postgres.NewUserReader(localeConnection(t))

	var zeroID identifier.ID

	_, found, err := reader.Find(t.Context(), zeroID)
	require.Error(t, err)
	assert.False(t, found)

	externalID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, found, err = reader.Find(ctx, externalID)
	require.ErrorIs(t, err, context.Canceled)
	assert.False(t, found)
	assert.NotContains(t, err.Error(), "editor@example.test")
}
