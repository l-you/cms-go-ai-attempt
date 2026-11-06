//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const schemaAuthorEnglish = "en-US"
const schemaAuthorUkrainian = "uk-UA"

func TestAuthorHistorySchemaRestoresOneLocaleWithNewVersion(t *testing.T) {
	t.Parallel()

	transaction, author := authorSchemaFixture(t)
	source := initialAuthorChange(t, transaction, author)
	changed := "changed biography"
	appendAuthorLocaleSchema(t, transaction, author, schemaAuthorEnglish, "", &changed)
	appendAuthorLocaleSchema(t, transaction, author, schemaAuthorEnglish, source, nil)
	_, err := transaction.Exec(t.Context(), authorSchemaImmediate)
	require.NoError(t, err)

	var global, english, ukrainian int

	var absent bool

	err = transaction.QueryRow(t.Context(), `SELECT shared.row_version, en.row_version, uk.row_version, en.bio IS NULL
        FROM public.authors AS shared
        JOIN public.author_translations AS en ON en.author_id = shared.id AND en.locale = 'en-US'
        JOIN public.author_translations AS uk ON uk.author_id = shared.id AND uk.locale = 'uk-UA'
        WHERE shared.id = $1`, author).Scan(&global, &english, &ukrainian, &absent)
	require.NoError(t, err)
	assert.Equal(t, 1, global)
	assert.Equal(t, 3, english)
	assert.Equal(t, 1, ukrainian)
	assert.True(t, absent)
}

func TestAuthorHistorySchemaRejectsRestoreFromOtherScope(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name       string
		otherOwner bool
	}{
		{"other locale", false},
		{"other author", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction, author := authorSchemaFixture(t)
			source := appendAuthorLocaleSchema(t, transaction, author, schemaAuthorEnglish, "", nil)
			target, code := author, schemaAuthorUkrainian

			if test.otherOwner {
				target, code = insertAuthorSchema(t, transaction, "other-author"), schemaAuthorEnglish
			}

			appendAuthorLocaleSchema(t, transaction, target, code, source, nil)
			_, err := transaction.Exec(t.Context(), authorSchemaImmediate)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestAuthorHistorySchemaRejectsCrossLocaleHead(t *testing.T) {
	t.Parallel()

	transaction, author := authorSchemaFixture(t)
	appendAuthorLocaleSchema(t, transaction, author, schemaAuthorEnglish, "", nil)
	_, err := transaction.Exec(t.Context(), `UPDATE public.author_translations AS target
        SET current_revision_id = source.current_revision_id, row_version = source.row_version
        FROM public.author_translations AS source
        WHERE target.author_id = $1 AND source.author_id = target.author_id
            AND target.locale = 'uk-UA' AND source.locale = 'en-US'`, author)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS author_translations_current_revision_fk IMMEDIATE")
	requireJobSQLState(t, err, "23503")
}

func initialAuthorChange(t *testing.T, transaction pgx.Tx, author string) string {
	t.Helper()

	var source string

	err := transaction.QueryRow(t.Context(),
		"SELECT change_id::text FROM public.author_revisions WHERE author_id = $1 AND row_version = 1",
		author).Scan(&source)
	require.NoError(t, err)

	return source
}

func appendAuthorLocaleSchema(
	t *testing.T, transaction pgx.Tx, author, code, source string, bio *string,
) string {
	t.Helper()

	var change string

	err := transaction.QueryRow(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin,
            command_id, restored_from_change_id)
        VALUES (uuidv7(), $1, 1, CASE WHEN $4 = '' THEN 2 ELSE 3 END, 1, gen_random_uuid(), NULLIF($4, '')::uuid)
        RETURNING id
    ), head AS (
        UPDATE public.author_translations
        SET bio = $5, row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE author_id = $2 AND locale = $3
        RETURNING author_id, locale, row_version, current_revision_id, name, bio
    )
    INSERT INTO public.author_translation_revisions (id, author_id, locale, row_version, change_id, name, bio)
    SELECT head.current_revision_id, head.author_id, head.locale, head.row_version, change.id, head.name, head.bio
    FROM head CROSS JOIN change RETURNING change_id::text`, acceptanceActorID, author, code, source, bio).Scan(&change)
	require.NoError(t, err)

	return change
}
