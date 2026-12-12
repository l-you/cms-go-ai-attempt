//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestExternalLinkLocaleWriteLockBlocksRegistryUpdate(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newAPIRoleFixture(t)
	writer, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, writer)

	queries := sqlgen.New(writer)
	require.NoError(t, queries.LockExternalLinkWriteLocales(ctx))

	owner := fixture.database.connection
	registry, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, registry)

	_, err = registry.Exec(ctx, "SET LOCAL lock_timeout = '100ms'")
	require.NoError(t, err)
	_, err = registry.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	requireJobSQLState(t, err, "55P03")
	require.NoError(t, registry.Rollback(ctx))
	require.NoError(t, writer.Commit(ctx))

	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
}
