//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostSearchProjectionWriterUsesRestrictedTransaction(t *testing.T) {
	t.Parallel()

	fixture, english, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	ukrainian := seedPostSearchSecondLocale(ctx, t, fixture.database.connection, english)
	owner := sqlgen.New(fixture.database.connection)
	_, err := owner.PublishPostPointers(ctx, english)
	require.NoError(t, err)
	_, err = owner.PublishPostPointers(ctx, ukrainian)
	require.NoError(t, err)

	postID, err := identifier.FromBytes(english.PostID.Bytes)
	require.NoError(t, err)
	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	require.NoError(t, postgres.RefreshPostSearchProjection(ctx, transaction, postID, locale.Ukrainian))
	require.NoError(t, transaction.Rollback(ctx))
	assertPostSearchDocumentCount(ctx, t, fixture.database.connection, english.PostID, 0)

	transaction, err = fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	require.NoError(t, postgres.RefreshPostSearchProjection(ctx, transaction, postID, ""))
	require.NoError(t, transaction.Commit(ctx))
	assertPostSearchDocumentCount(ctx, t, fixture.database.connection, english.PostID, 2)
	assertUkrainianSearchProjection(t, fixture.database.connection, ukrainian)
	assertPostSearchWriterSharedFanout(t, fixture.database.connection, english, postID)
}

func assertUkrainianSearchProjection(
	t *testing.T, database sqlgen.DBTX, input sqlgen.PublishPostPointersParams,
) {
	t.Helper()

	var body, seo string

	var exact bool

	err := database.QueryRow(t.Context(), `SELECT body_text, seo_text,
		post_global_revision_id = $3 AND post_locale_revision_id = $4
		FROM public.search_documents WHERE subject_kind = 1 AND subject_id = $1 AND locale = $2`,
		input.PostID, input.Locale, input.ExpectedSharedRevisionID, input.ExpectedLocaleRevisionID).
		Scan(&body, &seo, &exact)
	require.NoError(t, err)
	require.Equal(t, "Видимий текст", body)
	require.Equal(t, "Тема Опис", seo)
	require.True(t, exact)
}

func assertPostSearchWriterSharedFanout(
	t *testing.T, conn *pgx.Conn, input sqlgen.PublishPostPointersParams, postID identifier.ID,
) {
	t.Helper()

	ctx := t.Context()
	transaction, err := conn.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	require.NoError(t, queries.LockExternalLinkWriteLocales(ctx))

	previous := input.ExpectedSharedRevisionID
	input.ExpectedSharedRevisionID = appendSharedSearchDraft(ctx, t, transaction, input)
	_, err = queries.PublishPostPointers(ctx, input)
	require.NoError(t, err)
	require.NoError(t, postgres.RefreshPostSearchProjection(ctx, transaction, postID, ""))
	assertPostSearchSharedRevision(ctx, t, transaction, input.PostID, input.ExpectedSharedRevisionID)

	require.NoError(t, transaction.Rollback(ctx))
	assertPostSearchSharedRevision(ctx, t, conn, input.PostID, previous)
}

func appendSharedSearchDraft(
	ctx context.Context, t *testing.T, transaction pgx.Tx, input sqlgen.PublishPostPointersParams,
) pgtype.UUID {
	t.Helper()

	var params sqlgen.AppendPostSharedDraftParams

	var author pgtype.UUID

	err := transaction.QueryRow(ctx, `SELECT uuidv7() AS revision_id, uuidv7() AS change_id, gen_random_uuid(), author_id
		FROM public.post_global_revision_authors WHERE revision_id = $1 AND position = 0`,
		input.ExpectedSharedRevisionID).Scan(&params.RevisionID, &params.ChangeID, &params.CommandID, &author)
	require.NoError(t, err)
	require.NoError(t, params.ActorID.Scan(acceptanceActorID))
	params.PostID, params.ExpectedRevisionID = input.PostID, input.ExpectedSharedRevisionID
	params.AuthorIds, params.TagIds = []pgtype.UUID{author}, []pgtype.UUID{}
	_, err = sqlgen.New(transaction).AppendPostSharedDraft(ctx, params)
	require.NoError(t, err)

	return params.RevisionID
}

func assertPostSearchSharedRevision(
	ctx context.Context, t *testing.T, database sqlgen.DBTX, postID, revisionID pgtype.UUID,
) {
	t.Helper()

	var count int64

	err := database.QueryRow(ctx, `SELECT count(*) FROM public.search_documents AS document
		JOIN public.posts AS post ON post.id = document.subject_id
		WHERE document.subject_kind = 1 AND post.id = $1
			AND document.post_global_revision_id = $2 AND post.published_global_revision_id = $2`,
		postID, revisionID).Scan(&count)
	require.NoError(t, err)
	require.EqualValues(t, 2, count)
}
