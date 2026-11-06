//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func authorSchemaFixture(t *testing.T) (localeTestTransaction, string) {
	t.Helper()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	author := insertAuthorSchema(t, transaction, "test-author")

	return transaction, author
}

func insertAuthorSchema(t *testing.T, transaction pgx.Tx, slug string) string {
	t.Helper()

	var author, change string

	err := transaction.QueryRow(t.Context(), `INSERT INTO public.metadata_changes
        (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 1, 1, 1, gen_random_uuid()) RETURNING id::text`, acceptanceActorID).Scan(&change)
	require.NoError(t, err)

	err = transaction.QueryRow(t.Context(), `WITH head AS (
        INSERT INTO public.authors (id, slug, user_id, row_version, current_revision_id)
        VALUES (uuidv7(), $1, $2, 1, uuidv7())
        RETURNING id, slug, user_id, row_version, current_revision_id
    )
    INSERT INTO public.author_revisions (id, author_id, row_version, change_id, slug, user_id)
    SELECT current_revision_id, id, row_version, $3, slug, user_id FROM head
    RETURNING author_id::text`, slug, acceptanceActorID, change).Scan(&author)
	require.NoError(t, err)

	_, err = transaction.Exec(t.Context(), `WITH head AS (
        INSERT INTO public.author_translations (author_id, locale, name, origin, row_version, current_revision_id)
        SELECT $1, code, 'Name', 1, 1, uuidv7() FROM public.locales WHERE code IN ('en-US', 'uk-UA')
        RETURNING author_id, locale, name, row_version, current_revision_id
    )
    INSERT INTO public.author_translation_revisions (id, author_id, locale, row_version, change_id, name)
    SELECT current_revision_id, author_id, locale, row_version, $2, name FROM head`, author, change)
	require.NoError(t, err)

	return author
}
