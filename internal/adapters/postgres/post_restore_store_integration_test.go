//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostRestoreRestrictedStoreRollsBackAndReplays(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)
	current := savePostRestoreSource(t, fixture, post)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	service, scope := newPostRestoreServiceFixture(ctx, t, fixture)
	target := content.PostRestoreTarget{
		PostID: restoreStoreFixtureID(t, post.PostID), Locale: locale.English,
		SourceRevisionID:   restoreStoreFixtureID(t, post.ExpectedLocaleRevisionID),
		ExpectedRevisionID: restoreStoreFixtureID(t, current.RevisionID),
	}
	command := postRestoreFixtureCommand(t, target)

	assertRestoreCommitFailure(ctx, t, fixture, service, scope, command)
	saved, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, target.SourceRevisionID, saved.SourceRevisionID)
	require.EqualValues(t, 3, saved.Head.Version)

	replayed, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, saved, replayed)

	assertRestoreConflictKinds(ctx, t, service, scope, command, saved.Head.RevisionID)
}

func TestPostRestoreRestrictedStoreCopiesSharedHead(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	service, scope := newPostRestoreServiceFixture(ctx, t, fixture)

	var current sqlgen.AppendPostSharedDraftRow

	err := pgx.BeginFunc(ctx, fixture.database.connection, func(transaction pgx.Tx) error {
		current = changeSharedPostBeforeRestore(t, transaction, post)

		return nil
	})
	require.NoError(t, err)

	target := content.PostRestoreTarget{
		PostID: restoreStoreFixtureID(t, post.PostID), Locale: "",
		SourceRevisionID:   restoreStoreFixtureID(t, post.ExpectedSharedRevisionID),
		ExpectedRevisionID: restoreStoreFixtureID(t, current.ID),
	}
	command := postRestoreFixtureCommand(t, target)
	saved, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.EqualValues(t, 3, saved.Head.Version)
	require.Empty(t, saved.Locale)
	require.Equal(t, target.SourceRevisionID, saved.SourceRevisionID)
}

func TestPostRestoreRestrictedStoreRejectsClaimedHistoricalSlug(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)
	source := savePostRestoreSource(t, fixture, post)
	post.ExpectedLocaleRevisionID = source.RevisionID

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	var current pgtype.UUID

	err := pgx.BeginFunc(ctx, fixture.database.connection, func(transaction pgx.Tx) error {
		current = stageUnpublishedSearchDraft(t, sqlgen.New(transaction), post)
		insertPostRevisionAtLocale(t, transaction, 0, post.Locale, source.Slug)

		return nil
	})
	require.NoError(t, err)

	service, scope := newPostRestoreServiceFixture(ctx, t, fixture)
	target := content.PostRestoreTarget{
		PostID: restoreStoreFixtureID(t, post.PostID), Locale: locale.English,
		SourceRevisionID:   restoreStoreFixtureID(t, source.RevisionID),
		ExpectedRevisionID: restoreStoreFixtureID(t, current),
	}
	command := postRestoreFixtureCommand(t, target)
	result, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostDraftSlugTaken)
	require.Zero(t, result)
}

func assertRestoreConflictKinds(
	ctx context.Context, t *testing.T, service *application.PostRestoreService, scope *application.AuthScope,
	command content.PostRestore, current identifier.ID,
) {
	t.Helper()

	changed := command.Target()
	changed.SourceRevisionID = current
	conflict, err := content.NewPostRestore(command.CommandID(), changed)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, conflict)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	_, err = service.Apply(ctx, scope, postRestoreFixtureCommand(t, changed))
	require.ErrorIs(t, err, application.ErrPostDraftStale)

	changed.ExpectedRevisionID, changed.SourceRevisionID = current, changed.PostID
	_, err = service.Apply(ctx, scope, postRestoreFixtureCommand(t, changed))
	require.ErrorIs(t, err, application.ErrPostRestoreSourceUnavailable)
}

func assertRestoreCommitFailure(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.PostRestoreService,
	scope *application.AuthScope, command content.PostRestore,
) {
	t.Helper()

	owner := fixture.database.connection
	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_restore_store_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned restore store commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_restore_store_fixture AFTER INSERT ON public.post_restore_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_restore_store_fixture()`)
	require.NoError(t, err)

	result, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostRestoreUnavailable)
	require.Zero(t, result)

	target := command.Target()
	head, err := sqlgen.New(fixture.connection).ReadLivePostDraftHead(ctx, sqlgen.ReadLivePostDraftHeadParams{
		PostID: sqlPublishFixtureID(target.PostID), Locale: string(target.Locale),
	})
	require.NoError(t, err)
	require.Equal(t, target.ExpectedRevisionID.Bytes(), head.Bytes)

	var count int

	err = owner.QueryRow(ctx, "SELECT count(*) FROM public.audit_events WHERE operation_code = 16").Scan(&count)
	require.NoError(t, err)
	require.Zero(t, count)

	_, err = owner.Exec(ctx, "DROP TRIGGER reject_restore_store_fixture ON public.post_restore_receipts")
	require.NoError(t, err)
}

func newPostRestoreServiceFixture(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.PostRestoreService, *application.AuthScope) {
	t.Helper()

	_, scope := newPostCreationServiceFixture(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostRestoreService(postgres.NewPostRestoreStore(pool))
	require.NoError(t, err)

	return service, scope
}

func postRestoreFixtureCommand(t *testing.T, target content.PostRestoreTarget) content.PostRestore {
	t.Helper()

	command, err := content.NewPostRestore(sharedFixtureCommandID(t), target)
	require.NoError(t, err)

	return command
}

func restoreStoreFixtureID(t *testing.T, value pgtype.UUID) identifier.ID {
	t.Helper()

	id, err := identifier.FromBytes(value.Bytes)
	require.NoError(t, err)

	return id
}
