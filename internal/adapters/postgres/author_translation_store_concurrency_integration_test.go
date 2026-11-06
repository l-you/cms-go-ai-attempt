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
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorTranslationStoreWaitsOnAuthorAndRemovesDisabledProjection(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	create, scope := authorCreationStore(ctx, t, fixture)
	initial := authorCreationRequest(t, "Localized author", identifier.ID{}, identifier.ID{})
	text, err := content.NewAuthorTranslation(locale.Ukrainian, "Автор", nil)
	require.NoError(t, err)
	request, err := content.NewAuthorCreation(initial.CommandID(), initial.Profile(), text)
	require.NoError(t, err)
	created, err := create.Create(ctx, scope, request)
	require.NoError(t, err)

	_, err = fixture.database.connection.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)

	target := content.AuthorTranslationTarget{
		AuthorID: created.AuthorID, Locale: locale.Ukrainian,
		ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1,
	}
	command := fixtureAuthorTranslationEdit(t, target, "Нове ім’я")
	observer := apiRoleConnection(t, fixture.database.address)
	applyAuthorTranslationAfterRootLock(ctx, t, fixture, observer, scope, command)

	var documents int

	err = fixture.database.connection.QueryRow(ctx, "SELECT count(*) FROM public.search_documents").Scan(&documents)
	require.NoError(t, err)
	assert.Zero(t, documents)
}

func applyAuthorTranslationAfterRootLock(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, observer *pgx.Conn,
	scope *application.AuthScope, command content.AuthorTranslationCommand,
) {
	t.Helper()

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewAuthorTranslationService(postgres.NewAuthorTranslationStore(pool))
	require.NoError(t, err)
	holding, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
		defer cancel()

		err := holding.Rollback(cleanup)
		if err != nil {
			assert.ErrorIs(t, err, pgx.ErrTxClosed)
		}
	})

	_, err = holding.Exec(ctx, "SELECT id FROM public.authors WHERE id = $1 FOR NO KEY UPDATE",
		command.Target().AuthorID.String())
	require.NoError(t, err)

	outcome := make(chan error, 1)

	go func() {
		_, applyErr := service.Apply(ctx, scope, command)
		outcome <- applyErr
	}()

	blocker := int64(fixture.database.connection.PgConn().PID())
	waitAuthorTranslationRootLock(ctx, t, observer, fixture.role, blocker)

	require.NoError(t, holding.Commit(ctx))

	select {
	case err = <-outcome:
		require.NoError(t, err)
	case <-ctx.Done():
		require.FailNow(t, "author translation did not commit after releasing the root lock")
	}
}

func waitAuthorTranslationRootLock(
	ctx context.Context, t *testing.T, observer *pgx.Conn, role string, blocker int64,
) {
	t.Helper()

	wait, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	poll := time.NewTicker(10 * time.Millisecond)
	defer poll.Stop()

	for {
		var blocked bool

		err := observer.QueryRow(wait, `SELECT EXISTS (
            SELECT 1 FROM pg_catalog.pg_stat_activity
            WHERE usename = $1 AND query LIKE '%LockAuthorForTranslationWrite%'
                AND $2::bigint::integer = ANY(pg_blocking_pids(pid))
        )`, role, blocker).Scan(&blocked)
		require.NoError(t, err, "observe the restricted author lock")

		if blocked {
			return
		}

		select {
		case <-wait.Done():
			require.FailNow(t, "restricted writer did not wait for the author root lock")
		case <-poll.C:
		}
	}
}
