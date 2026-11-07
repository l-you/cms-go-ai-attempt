//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteStoreWaitsOnRootAndRemovesDisabledProjection(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	name, err := content.NewTagIdentifier("Disabled")
	require.NoError(t, err)
	text, err := content.NewTagTranslation(locale.Ukrainian, "Назва")
	require.NoError(t, err)
	request, err := content.NewTagCreation(sharedFixtureCommandID(t), name, text)
	require.NoError(t, err)
	created, err := fixture.create.Create(ctx, fixture.scope, request)
	require.NoError(t, err)
	_, err = fixture.role.database.connection.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	observer := apiRoleConnection(t, fixture.role.database.address)
	holding, err := fixture.role.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, holding)

	_, err = holding.Exec(ctx, "SELECT id FROM public.tags WHERE id = $1 FOR NO KEY UPDATE", created.TagID.String())
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: locale.Ukrainian,
		ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1}
	command := tagTitleEditFixture(t, target, "Нова назва")
	outcome := make(chan error, 1)

	go func() {
		_, applyError := fixture.writes.Apply(ctx, fixture.scope, command)
		outcome <- applyError
	}()

	require.Eventually(t, func() bool {
		var blocked bool

		queryError := observer.QueryRow(ctx, `SELECT EXISTS (
            SELECT 1 FROM pg_catalog.pg_stat_activity
            WHERE usename = $1 AND query LIKE '%LockTagForWrite%'
                AND $2::bigint::integer = ANY(pg_blocking_pids(pid))
        )`, fixture.role.role, int64(fixture.role.database.connection.PgConn().PID())).Scan(&blocked)

		return queryError == nil && blocked
	}, 3*time.Second, 10*time.Millisecond, "restricted tag writer must wait on the common root lock")
	require.NoError(t, holding.Commit(ctx))

	select {
	case err = <-outcome:
		require.NoError(t, err)
	case <-ctx.Done():
		require.FailNow(t, "tag writer did not finish after root lock release")
	}

	var count int

	require.NoError(t, fixture.role.database.connection.QueryRow(ctx,
		"SELECT count(*) FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1",
		created.TagID.String()).Scan(&count))
	require.Zero(t, count)
}
