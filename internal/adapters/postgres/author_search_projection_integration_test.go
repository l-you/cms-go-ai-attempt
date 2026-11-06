//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestAuthorSearchProjectionUsesCanonicalLocale(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationSQL(t)
	queries := sqlgen.New(database.connection)
	edit := authorTranslationSQLParams(t, initial, 1)
	edit.Name = "Writing"
	_, err := queries.SaveAuthorTranslationRevision(t.Context(), edit)
	require.NoError(t, err)

	params := sqlgen.RefreshAuthorSearchDocumentParams{
		AuthorID: initial.AuthorID, Locale: pgtype.Text{String: initial.Locale, Valid: true},
	}
	refreshed, err := queries.RefreshAuthorSearchDocument(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 1, refreshed)

	var title, dictionary string

	var matches, exact bool

	err = database.connection.QueryRow(t.Context(), `SELECT display_title, search_config::text,
        search_vector @@ plainto_tsquery('english', 'write'),
        author_global_revision_id = $2 AND author_locale_revision_id = $3
        FROM public.search_documents WHERE subject_id = $1 AND locale = 'en-US'`,
		initial.AuthorID, initial.GlobalRevisionID, edit.RevisionID).Scan(&title, &dictionary, &matches, &exact)
	require.NoError(t, err)
	assert.Equal(t, edit.Name, title)
	assert.Equal(t, "english", dictionary)
	assert.True(t, matches)
	assert.True(t, exact)

	_, err = database.connection.Exec(t.Context(), `UPDATE public.search_documents
        SET search_config = 'pg_catalog.simple'::regconfig WHERE subject_id = $1`, initial.AuthorID)
	requireJobSQLState(t, err, "23503")
	_, err = database.connection.Exec(t.Context(), `UPDATE public.search_documents
        SET locale = 'uk-UA', search_config = 'pg_catalog.simple'::regconfig WHERE subject_id = $1`, initial.AuthorID)
	requireJobSQLState(t, err, "23503")

	params.Locale = pgtype.Text{String: schemaAuthorUkrainian, Valid: true}
	refreshed, err = queries.RefreshAuthorSearchDocument(t.Context(), params)
	require.NoError(t, err)
	assert.Zero(t, refreshed)
}

func TestAuthorSearchProjectionRemovesDisabledLocale(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationSQL(t)
	queries := sqlgen.New(database.connection)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(t.Context(), "UPDATE public.locales SET is_default = false WHERE code = 'en-US'")
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "UPDATE public.locales SET is_default = true WHERE code = 'uk-UA'")
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(t.Context()))

	params := sqlgen.RefreshAuthorSearchDocumentParams{
		AuthorID: initial.AuthorID, Locale: pgtype.Text{String: initial.Locale, Valid: true},
	}
	refreshed, err := queries.RefreshAuthorSearchDocument(t.Context(), params)
	require.NoError(t, err)
	require.EqualValues(t, 1, refreshed)
	_, err = database.connection.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'en-US'")
	require.NoError(t, err)
	refreshed, err = queries.RefreshAuthorSearchDocument(t.Context(), params)
	require.NoError(t, err)
	assert.Zero(t, refreshed)

	var documents int

	err = database.connection.QueryRow(t.Context(),
		"SELECT count(*) FROM public.search_documents WHERE subject_id = $1", initial.AuthorID).Scan(&documents)
	require.NoError(t, err)
	assert.Zero(t, documents)
}
