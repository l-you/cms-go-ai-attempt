//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestSavePostLocalizedDraftSQL(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	postID, revisionID := insertPostRevision(t, fixture.transaction)
	link, err := insertExternalLinkSchema(t.Context(), fixture.transaction, "https://example.com/draft")
	require.NoError(t, err)

	queries := sqlgen.New(fixture.transaction)
	params := draftSQLParams(t.Context(), t, fixture.transaction, postID, revisionID)

	var absent pgtype.UUID

	params.TargetPostIds = []pgtype.UUID{params.PostID, absent, params.PostID}
	params.ExternalLinkIds = []pgtype.UUID{absent, link.linkID, absent}

	saved, err := queries.AppendPostTranslationDraft(t.Context(), params)
	require.NoError(t, err)
	require.Equal(t, params.RevisionID, saved.ID)
	require.EqualValues(t, 2, saved.Sequence)

	_, err = queries.AppendPostTranslationDraft(t.Context(), params)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	occurrences, err := queries.ListPostRevisionLinks(t.Context(), saved.ID)
	require.NoError(t, err)
	require.Len(t, occurrences, 3)
	require.Equal(t, params.PostID, occurrences[0].TargetPostID)
	require.Equal(t, link.linkID, occurrences[1].ExternalLinkID)
	require.Equal(t, occurrences[0].TargetPostID, occurrences[2].TargetPostID)
	require.NoError(t, fixture.transaction.Commit(t.Context()))
}

func TestSavePostLocalizedDraftSQLRejectsMissingTarget(t *testing.T) {
	t.Parallel()

	fixture := newPostRevisionFixture(t)
	postID, revisionID := insertPostRevision(t, fixture.transaction)
	params := draftSQLParams(t.Context(), t, fixture.transaction, postID, revisionID)

	var missing, absent pgtype.UUID

	require.NoError(t, fixture.transaction.QueryRow(t.Context(), "SELECT uuidv7()").Scan(&missing))

	params.TargetPostIds = []pgtype.UUID{missing}
	params.ExternalLinkIds = []pgtype.UUID{absent}

	attempt, err := fixture.transaction.Begin(t.Context())
	require.NoError(t, err)

	_, err = sqlgen.New(attempt).AppendPostTranslationDraft(t.Context(), params)
	requireJobSQLState(t, err, "23503")
	require.NoError(t, attempt.Rollback(t.Context()))

	var (
		unchanged string
		changes   int
	)

	err = fixture.transaction.QueryRow(t.Context(), `SELECT draft_revision_id::text,
		(SELECT count(*) FROM public.post_changes WHERE post_id = $1)
		FROM public.post_translations WHERE post_id = $1 AND locale = $2`,
		params.PostID, params.Locale).Scan(&unchanged, &changes)
	require.NoError(t, err)
	require.Equal(t, revisionID, unchanged)
	require.Equal(t, 1, changes)
	require.NoError(t, fixture.transaction.Commit(t.Context()))
}

func draftSQLParams(
	ctx context.Context, t *testing.T, transaction pgx.Tx, postID, revisionID string,
) sqlgen.AppendPostTranslationDraftParams {
	t.Helper()

	var params sqlgen.AppendPostTranslationDraftParams

	require.NoError(t, params.PostID.Scan(postID))
	require.NoError(t, params.ExpectedRevisionID.Scan(revisionID))

	err := transaction.QueryRow(ctx, "SELECT uuidv7() AS revision, uuidv7(), gen_random_uuid(), $1::uuid",
		acceptanceActorID).Scan(&params.RevisionID, &params.ChangeID, &params.CommandID, &params.ActorID)
	require.NoError(t, err)

	params.Locale = schemaAuthorEnglish
	params.Origin, params.SaveKind = 1, 2
	params.Title, params.Content, params.Slug = "Draft", "draft body", "sample"

	return params
}
