//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestUnpublishPostLocaleRevokesRoutesAndSearchAtomically(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	first := publishUnpublishFixture(ctx, t, owner, english)
	publishUnpublishFixture(ctx, t, owner, ukrainian)
	english.ExpectedLocaleRevisionID = stageUnpublishedSearchDraft(t, sqlgen.New(owner), english)
	publishUnpublishFixture(ctx, t, owner, english)
	future := appendUnpublishFixtureDraft(ctx, t, owner, english, "future-draft")
	assertPostSearchDocumentCount(ctx, t, owner, english.PostID, 2)

	params := sqlgen.UnpublishPostLocaleParams{
		PostID: english.PostID, Locale: english.Locale, ExpectedSharedRevisionID: first.PublishedGlobalRevisionID,
		ExpectedPublishedRevisionID: first.PublishedRevisionID,
	}
	_, err := sqlgen.New(fixture.connection).UnpublishPostLocale(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	params.ExpectedPublishedRevisionID = english.ExpectedLocaleRevisionID
	assertUnpublishRollback(ctx, t, fixture, params)

	saved, err := sqlgen.New(fixture.connection).UnpublishPostLocale(ctx, params)
	require.NoError(t, err)
	require.Equal(t, english.ExpectedLocaleRevisionID, saved.UnpublishedRevisionID)
	require.Equal(t, first.FirstPublishedAt, saved.FirstPublishedAt)
	assertUnpublishedScope(ctx, t, fixture, params, future)
	assertUnpublishedSlugReserved(t, owner, params)

	english.ExpectedLocaleRevisionID = future
	staged := appendUnpublishFixtureDraft(ctx, t, owner, english, "pending-search")
	english.ExpectedLocaleRevisionID = staged
	english.ExpectedLocaleRevisionID = appendUnpublishFixtureDraft(ctx, t, owner, english, "future-draft")
	republished := publishUnpublishFixture(ctx, t, owner, english)
	require.Equal(t, first.FirstPublishedAt, republished.FirstPublishedAt)
	assertPublicPostRoute(ctx, t, fixture, "pending-search", "future-draft", "draft body")
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "future-draft", "draft body")
}

func publishUnpublishFixture(
	ctx context.Context, t *testing.T, owner *pgx.Conn, input sqlgen.PublishPostPointersParams,
) sqlgen.PublishPostPointersRow {
	t.Helper()

	queries := sqlgen.New(owner)
	published, err := queries.PublishPostPointers(ctx, input)
	require.NoError(t, err)
	count, err := queries.StorePostSearchDocument(ctx, sqlgen.StorePostSearchDocumentParams{
		PostID: input.PostID, Locale: input.Locale, SharedRevisionID: published.PublishedGlobalRevisionID,
		LocaleRevisionID: published.PublishedRevisionID, BodyText: "indexed fixture",
	})
	require.NoError(t, err)
	require.EqualValues(t, 1, count)

	return published
}

func appendUnpublishFixtureDraft(
	ctx context.Context, t *testing.T, owner *pgx.Conn, input sqlgen.PublishPostPointersParams, slug string,
) pgtype.UUID {
	t.Helper()

	var revision pgtype.UUID

	require.NoError(t, pgx.BeginFunc(ctx, owner, func(transaction pgx.Tx) error {
		draft := draftSQLParams(ctx, t, transaction, input.PostID.String(), input.ExpectedLocaleRevisionID.String())
		draft.Slug = slug
		draft.TargetPostIds, draft.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
		saved, err := sqlgen.New(transaction).AppendPostTranslationDraft(ctx, draft)
		revision = saved.ID

		if err != nil {
			return fmt.Errorf("append fixture draft: %w", err)
		}

		return nil
	}))

	return revision
}

func assertUnpublishRollback(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, params sqlgen.UnpublishPostLocaleParams,
) {
	t.Helper()

	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(ctx) }()

	_, err = sqlgen.New(transaction).UnpublishPostLocale(ctx, params)
	require.NoError(t, err)
	require.NoError(t, transaction.Rollback(ctx))
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "pending-search", "Unpublished material")
	assertPostSearchDocumentCount(ctx, t, fixture.database.connection, params.PostID, 2)
}

func assertUnpublishedScope(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, params sqlgen.UnpublishPostLocaleParams,
	future pgtype.UUID,
) {
	t.Helper()

	queries := sqlgen.New(fixture.connection)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
	assertPublicPostRoute(ctx, t, fixture, "pending-search", "", "")
	ukrainian, err := queries.FindPublicPostRoute(ctx, sqlgen.FindPublicPostRouteParams{
		Locale: schemaAuthorUkrainian, Slug: "projection-uk",
	})
	require.NoError(t, err)
	require.Equal(t, params.PostID, ukrainian.ID)
	assertPostSearchDocumentCount(ctx, t, fixture.database.connection, params.PostID, 1)

	head, err := queries.ReadLivePostDraftHead(ctx, sqlgen.ReadLivePostDraftHeadParams{
		PostID: params.PostID, Locale: params.Locale,
	})
	require.NoError(t, err)
	require.Equal(t, future, head)

	historical, err := queries.ReadPostLocaleHistorySnapshot(ctx, sqlgen.ReadPostLocaleHistorySnapshotParams{
		PostID: params.PostID, Locale: params.Locale, RevisionID: params.ExpectedPublishedRevisionID,
	})
	require.NoError(t, err)
	require.Equal(t, "pending-search", historical.Slug)
}

func assertUnpublishedSlugReserved(
	t *testing.T, owner *pgx.Conn, params sqlgen.UnpublishPostLocaleParams,
) {
	t.Helper()

	ctx := t.Context()

	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	insertPostRevisionAtLocale(t, transaction, 0, params.Locale, "pending-search")
	requireJobSQLState(t, transaction.Commit(ctx), "23505")
}

func TestUnpublishRetainedRouteMigrationPreservesPublishedPost(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostSearch)
	for range 6 {
		applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	}

	ctx := t.Context()
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113001900")
	postID := seedPostBeforePublishSchema(t, owner)
	seedBeforeRestorePublication(t, owner, postID)
	before := readBeforeRestoreAudit(t, owner, postID)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002000")
	require.JSONEq(t, before, readBeforeRestoreAudit(t, owner, postID))

	var published, retained bool

	err := owner.QueryRow(ctx, `SELECT is_published, is_retained FROM public.post_slugs
		WHERE post_id = $1 AND is_published`, postID).Scan(&published, &retained)
	require.NoError(t, err)
	require.True(t, published)
	require.False(t, retained)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002100")
	require.JSONEq(t, before, readBeforeRestoreAudit(t, owner, postID))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002200")
	require.JSONEq(t, before, readBeforeRestoreAudit(t, owner, postID))
	err = owner.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM public.post_slugs
		WHERE post_id = $1 AND is_published)`, postID).Scan(&published)
	require.NoError(t, err)
	require.True(t, published)
}

func TestUnpublishPostLocaleRejectsConcurrentPublication(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	old := publishUnpublishFixture(ctx, t, owner, input)
	input.ExpectedLocaleRevisionID = stageUnpublishedSearchDraft(t, sqlgen.New(owner), input)

	writer, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, writer)

	_, err = sqlgen.New(writer).PublishPostPointers(ctx, input)
	require.NoError(t, err)

	params := sqlgen.UnpublishPostLocaleParams{
		PostID: input.PostID, Locale: input.Locale, ExpectedSharedRevisionID: old.PublishedGlobalRevisionID,
		ExpectedPublishedRevisionID: old.PublishedRevisionID,
	}
	result := make(chan error, 1)
	pid := int64(fixture.connection.PgConn().PID())

	go func() {
		_, unpublishErr := sqlgen.New(fixture.connection).UnpublishPostLocale(ctx, params)
		result <- unpublishErr
	}()

	observer := apiRoleConnection(t, fixture.database.address)
	require.Eventually(t, func() bool {
		return jobFenceBackendBlocked(t, observer, pid)
	}, 3*time.Second, 10*time.Millisecond, "unpublish must wait on the publishing transaction")

	require.NoError(t, writer.Commit(ctx))
	require.ErrorIs(t, <-result, pgx.ErrNoRows)
	assertPublicPostRoute(ctx, t, fixture, "pending-search", "pending-search", "Unpublished material")
}
