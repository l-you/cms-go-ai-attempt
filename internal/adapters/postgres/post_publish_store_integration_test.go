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

func TestPostPublishRestrictedStoreReplayAndRollback(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	creation, scope := newPostCreationServiceFixture(ctx, t, fixture)
	created, err := creation.Create(ctx, scope, restrictedPostCreation(t, fixture))
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostPublishService(postgres.NewPostPublishStore(pool))
	require.NoError(t, err)

	target := content.PostPublishTarget{
		PostID: created.PostID, SharedRevisionID: created.GlobalRevisionID,
		LocaleRevisionID: created.RevisionID, Locale: locale.English, Mode: content.PublishLocaleOnly,
	}
	command, err := content.NewPostPublish(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostPublishSharedRequired)

	target.Mode = content.PublishLocaleAndShared
	command, err = content.NewPostPublish(command.CommandID(), target)
	require.NoError(t, err)
	assertPublishStoreCommitFailure(ctx, t, fixture, service, scope, command)
	assertPublishStoreAccepted(ctx, t, fixture, service, scope, command)
	assertPublishStoreLocaleScope(ctx, t, fixture, service, scope, target)
}

func assertPublishStoreAccepted(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.PostPublishService,
	scope *application.AuthScope, command content.PostPublish,
) {
	t.Helper()

	receipt, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, command.Target().LocaleRevisionID, receipt.LocaleRevisionID)
	require.False(t, receipt.FirstPublishedAt.IsZero())

	replay, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, receipt, replay)

	target := command.Target()
	target.Mode = content.PublishLocaleOnly
	conflict, err := content.NewPostPublish(command.CommandID(), target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, conflict)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	target.LocaleRevisionID = target.SharedRevisionID
	stale, err := content.NewPostPublish(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, stale)
	require.ErrorIs(t, err, application.ErrPostDraftStale)

	assertPublishStoreBundle(ctx, t, fixture, command)
}

func assertPublishStoreCommitFailure(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.PostPublishService,
	scope *application.AuthScope, command content.PostPublish,
) {
	t.Helper()

	owner := fixture.database.connection
	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_post_publish_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned publication commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_post_publish_fixture AFTER INSERT ON public.post_publish_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_post_publish_fixture()`)
	require.NoError(t, err)

	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostPublishUnavailable)
	require.Zero(t, receipt)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
	require.Zero(t, postPublishAuditCount(ctx, t, owner, sqlPublishFixtureID(command.CommandID())))
	assertPostSearchDocumentCount(ctx, t, owner, sqlPublishFixtureID(command.Target().PostID), 0)

	_, err = owner.Exec(ctx, "DROP TRIGGER reject_post_publish_fixture ON public.post_publish_receipts")
	require.NoError(t, err)
}

func assertPublishStoreBundle(ctx context.Context, t *testing.T, fixture apiRoleFixture, command content.PostPublish) {
	t.Helper()

	target := command.Target()
	postID := sqlPublishFixtureID(target.PostID)

	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")
	require.Equal(t, 1, postPublishAuditCount(ctx, t, fixture.database.connection,
		sqlPublishFixtureID(command.CommandID())))
	assertPostSearchDocumentCount(ctx, t, fixture.database.connection, postID, 1)

	source, err := sqlgen.New(fixture.database.connection).LoadPostSearchSources(ctx,
		sqlgen.LoadPostSearchSourcesParams{PostID: postID, Locale: pgtype.Text{String: "", Valid: false}})
	require.NoError(t, err)
	require.Len(t, source, 1)
	require.Equal(t, sqlPublishFixtureID(target.SharedRevisionID), source[0].SharedRevisionID)
}

func sqlPublishFixtureID(value identifier.ID) pgtype.UUID {
	return pgtype.UUID{Bytes: value.Bytes(), Valid: true}
}

func assertPublishStoreLocaleScope(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.PostPublishService,
	scope *application.AuthScope, target content.PostPublishTarget,
) {
	t.Helper()

	owner := fixture.database.connection
	previous := target.SharedRevisionID
	input := sqlgen.PublishPostPointersParams{
		PostID: sqlPublishFixtureID(target.PostID), Locale: string(target.Locale), PublishShared: true,
		ExpectedSharedRevisionID: sqlPublishFixtureID(previous),
		ExpectedLocaleRevisionID: sqlPublishFixtureID(target.LocaleRevisionID),
	}
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, input)
	localizedID, err := identifier.FromBytes(ukrainian.ExpectedLocaleRevisionID.Bytes)
	require.NoError(t, err)

	target.Locale, target.LocaleRevisionID, target.Mode = locale.Ukrainian, localizedID, content.PublishLocaleOnly
	first := applyNewPublishStoreCommand(ctx, t, service, scope, target)
	require.Equal(t, previous, first.SharedRevisionID)

	target.SharedRevisionID = saveSecondPublishSharedDraft(ctx, t, fixture, input)
	localized := applyNewPublishStoreCommand(ctx, t, service, scope, target)
	require.Equal(t, previous, localized.SharedRevisionID)
	require.Equal(t, first.FirstPublishedAt, localized.FirstPublishedAt)
	assertPostSearchSharedRevision(ctx, t, owner, input.PostID, sqlPublishFixtureID(previous))

	target.Mode = content.PublishLocaleAndShared
	shared := applyNewPublishStoreCommand(ctx, t, service, scope, target)
	require.Equal(t, target.SharedRevisionID, shared.SharedRevisionID)
	require.Equal(t, first.FirstPublishedAt, shared.FirstPublishedAt)
	assertPostSearchSharedRevision(ctx, t, owner, input.PostID, sqlPublishFixtureID(target.SharedRevisionID))
}

func saveSecondPublishSharedDraft(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams,
) identifier.ID {
	t.Helper()

	var revision pgtype.UUID

	err := pgx.BeginFunc(ctx, fixture.database.connection, func(transaction pgx.Tx) error {
		revision = appendSharedSearchDraft(ctx, t, transaction, input)

		return nil
	})
	require.NoError(t, err)

	revisionID, err := identifier.FromBytes(revision.Bytes)
	require.NoError(t, err)

	return revisionID
}

func applyNewPublishStoreCommand(
	ctx context.Context, t *testing.T, service *application.PostPublishService,
	scope *application.AuthScope, target content.PostPublishTarget,
) application.PostPublishReceipt {
	t.Helper()

	command, err := content.NewPostPublish(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	receipt, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)

	return receipt
}
