//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestPostHistoryQueriesUseExactScopeAndSequence(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, input)
	_, err := sqlgen.New(owner).PublishPostPointers(ctx, input)
	require.NoError(t, err)

	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	draft := stageUnpublishedSearchDraft(t, sqlgen.New(transaction), input)
	shared := appendSharedSearchDraft(ctx, t, transaction, input)
	require.NoError(t, transaction.Commit(ctx))

	reader := sqlgen.New(fixture.connection)
	localized := sqlgen.ListPostLocaleHistoryParams{
		PostID: input.PostID, Locale: input.Locale, BeforeSequence: pgtype.Int8{Int64: 0, Valid: false}, FetchLimit: 1,
	}
	page, err := reader.ListPostLocaleHistory(ctx, localized)
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, draft, page[0].RevisionID)
	require.True(t, page[0].IsCurrentDraft)
	require.False(t, page[0].IsCurrentPublished)

	localized.BeforeSequence = pgtype.Int8{Int64: page[0].Sequence, Valid: true}
	page, err = reader.ListPostLocaleHistory(ctx, localized)
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, input.ExpectedLocaleRevisionID, page[0].RevisionID)
	require.False(t, page[0].IsCurrentDraft)
	require.True(t, page[0].IsCurrentPublished)

	assertPostHistorySharedPage(t, reader, input, shared)
	assertPostHistorySnapshotScope(t, reader, input, ukrainian, draft)
	assertPostHistoryDisabledLocale(t, fixture, ukrainian)
}

func assertPostHistorySharedPage(
	t *testing.T, reader *sqlgen.Queries, input sqlgen.PublishPostPointersParams, shared pgtype.UUID,
) {
	t.Helper()

	page, err := reader.ListPostSharedHistory(t.Context(), sqlgen.ListPostSharedHistoryParams{
		PostID: input.PostID, BeforeSequence: pgtype.Int8{Int64: 0, Valid: false}, FetchLimit: 2,
	})
	require.NoError(t, err)
	require.Len(t, page, 2)
	require.Equal(t, shared, page[0].RevisionID)
	require.True(t, page[0].IsCurrentDraft)
	require.Equal(t, input.ExpectedSharedRevisionID, page[1].RevisionID)
	require.True(t, page[1].IsCurrentPublished)
	assertPostHistorySharedSnapshot(t, reader, input)
}

func assertPostHistorySnapshotScope(
	t *testing.T, reader *sqlgen.Queries, input, ukrainian sqlgen.PublishPostPointersParams, draft pgtype.UUID,
) {
	t.Helper()

	key := sqlgen.ReadPostLocaleHistorySnapshotParams{
		PostID: input.PostID, Locale: ukrainian.Locale, RevisionID: draft,
	}
	_, err := reader.ReadPostLocaleHistorySnapshot(t.Context(), key)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	key.Locale, key.RevisionID = input.Locale, input.ExpectedLocaleRevisionID
	row, err := reader.ReadPostLocaleHistorySnapshot(t.Context(), key)
	require.NoError(t, err)
	require.Equal(t, "Initial draft", row.Markdown)
	require.Equal(t, "restricted-post", row.Slug)
}

func assertPostHistorySharedSnapshot(t *testing.T, reader *sqlgen.Queries, input sqlgen.PublishPostPointersParams) {
	t.Helper()

	ctx := t.Context()
	key := sqlgen.ReadPostSharedHistorySnapshotParams{
		PostID: input.PostID, RevisionID: input.ExpectedSharedRevisionID,
	}
	row, err := reader.ReadPostSharedHistorySnapshot(ctx, key)
	require.NoError(t, err)
	require.EqualValues(t, 1, row.Sequence)
	require.Len(t, row.AuthorIds, 1)
	require.Empty(t, row.TagIds)

	key.PostID = input.ExpectedLocaleRevisionID
	_, err = reader.ReadPostSharedHistorySnapshot(ctx, key)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}

func assertPostHistoryDisabledLocale(t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams) {
	t.Helper()

	ctx := t.Context()
	_, err := fixture.database.connection.Exec(ctx,
		"UPDATE public.locales SET enabled = false WHERE code = $1", input.Locale)
	require.NoError(t, err)

	page, err := sqlgen.New(fixture.connection).ListPostLocaleHistory(ctx, sqlgen.ListPostLocaleHistoryParams{
		PostID: input.PostID, Locale: input.Locale, BeforeSequence: pgtype.Int8{Int64: 0, Valid: false}, FetchLimit: 2,
	})
	require.NoError(t, err)
	require.Len(t, page, 1)
	require.Equal(t, input.ExpectedLocaleRevisionID, page[0].RevisionID)
}
