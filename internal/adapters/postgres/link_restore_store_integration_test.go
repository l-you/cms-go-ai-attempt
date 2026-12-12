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
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkRestoreStoreCommitsAndReplaysUnderAPIRole(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	creation, scope := externalLinkStoreFixture(ctx, t, fixture)
	created, err := creation.Create(ctx, scope,
		externalLinkStoreRequest(t, sharedFixtureCommandID(t), externalLinkSQLTarget, externalLinkSQLTitle))
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewExternalLinkRestoreService(postgres.NewExternalLinkRestoreStore(pool))
	require.NoError(t, err)

	target := content.ExternalLinkRestoreTarget{
		LinkID: created.ExternalLinkID, Locale: locale.Ukrainian,
		ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1,
	}
	command, err := content.NewExternalLinkRestore(sharedFixtureCommandID(t), target, created.LocaleRevisionID)
	require.NoError(t, err)
	result, err := service.Restore(ctx, scope, command)
	require.NoError(t, err)
	assert.EqualValues(t, 2, result.State.Head.Version)

	replay, err := service.Restore(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, result, replay)

	target.Locale = ""
	target.ExpectedRevisionID = created.GlobalRevisionID
	changed, err := content.NewExternalLinkRestore(command.CommandID(), target, created.GlobalRevisionID)
	require.NoError(t, err)
	_, err = service.Restore(ctx, scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	shared, err := content.NewExternalLinkRestore(sharedFixtureCommandID(t), target, created.GlobalRevisionID)
	require.NoError(t, err)
	assertLinkRestoreCommitRollback(ctx, t, fixture, service, scope, shared)

	global, err := service.Restore(ctx, scope, shared)
	require.NoError(t, err)
	assert.EqualValues(t, 2, global.State.Head.Version)

	var audits int

	err = fixture.connection.QueryRow(ctx,
		"SELECT count(*) FROM public.audit_events WHERE operation_code = 10 AND action_code = 19").Scan(&audits)
	require.NoError(t, err)
	assert.Equal(t, 2, audits)
}

func assertLinkRestoreCommitRollback(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.ExternalLinkRestoreService,
	scope *application.AuthScope, command content.ExternalLinkRestore,
) {
	t.Helper()

	owner := fixture.database.connection
	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_restore_commit() RETURNS trigger
        LANGUAGE plpgsql AS $$ BEGIN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned restore commit failure';
        END $$;
        CREATE CONSTRAINT TRIGGER reject_restore_commit AFTER INSERT ON public.idempotency_keys
        DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 10)
        EXECUTE FUNCTION public.reject_restore_commit()`)
	require.NoError(t, err)

	receipt, err := service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkRestoreUnavailable)
	assert.Zero(t, receipt)

	var version int64

	err = fixture.connection.QueryRow(ctx, "SELECT row_version FROM public.external_links WHERE id = $1",
		command.Target().LinkID.String()).Scan(&version)
	require.NoError(t, err)
	assert.Equal(t, command.Target().ExpectedVersion, version)

	_, err = owner.Exec(ctx, "DROP TRIGGER reject_restore_commit ON public.idempotency_keys")
	require.NoError(t, err)
}
