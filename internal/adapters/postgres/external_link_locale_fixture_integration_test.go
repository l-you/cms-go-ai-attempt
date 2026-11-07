//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type externalLinkLocaleRow struct {
	revisionID, changeID pgtype.UUID
	version              int64
}

func insertExternalLinkLocale(
	ctx context.Context, writer sqlgen.DBTX, shared externalLinkSchemaRow, code locale.Code, title string,
) (externalLinkLocaleRow, error) {
	var row externalLinkLocaleRow

	err := writer.QueryRow(ctx, `WITH head AS (
        INSERT INTO public.external_link_translations
            (external_link_id, locale, title, origin, row_version, current_revision_id)
        VALUES ($1, $2, $3, 1, 1, uuidv7()) RETURNING current_revision_id
    ) INSERT INTO public.external_link_translation_revisions
        (id, external_link_id, locale, row_version, change_id, title)
    SELECT current_revision_id, $1, $2, 1, $4, $3 FROM head RETURNING id, change_id, row_version`,
		shared.linkID, string(code), title, shared.changeID).Scan(&row.revisionID, &row.changeID, &row.version)
	if err != nil {
		return row, fmt.Errorf("insert external link locale fixture: %w", err)
	}

	return row, nil
}

type externalLinkLocaleInput struct {
	linkID pgtype.UUID
	code   locale.Code
	title  string
	source pgtype.UUID
}

func writeExternalLinkLocale(
	ctx context.Context, writer sqlgen.DBTX, input externalLinkLocaleInput,
) (externalLinkLocaleRow, error) {
	var row externalLinkLocaleRow

	err := writer.QueryRow(ctx, `WITH change AS (
        INSERT INTO public.metadata_changes
            (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
        VALUES (uuidv7(), $1, 3, CASE WHEN $2::uuid IS NULL THEN 2 ELSE 3 END,
            1, gen_random_uuid(), $2) RETURNING id
    ), head AS (
        UPDATE public.external_link_translations SET title = $5, origin = 1,
            row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE external_link_id = $3 AND locale = $4
        RETURNING current_revision_id, row_version, title
    ) INSERT INTO public.external_link_translation_revisions
        (id, external_link_id, locale, row_version, change_id, title)
    SELECT head.current_revision_id, $3, $4, head.row_version, change.id, head.title FROM head CROSS JOIN change
    RETURNING id, change_id, row_version`, acceptanceActorID, input.source, input.linkID,
		string(input.code), input.title).Scan(&row.revisionID, &row.changeID, &row.version)
	if err != nil {
		return row, fmt.Errorf("write external link locale fixture: %w", err)
	}

	return row, nil
}

type externalLinkLocalesFixture struct {
	database acceptanceDatabaseFixture
	shared   externalLinkSchemaRow
	english  externalLinkLocaleRow
}

const externalLinkLocaleTarget = "https://example.com/title-history"

func newExternalLinkLocalesFixture(t *testing.T) externalLinkLocalesFixture {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	shared, err := insertExternalLinkSchema(t.Context(), database.connection, externalLinkLocaleTarget)
	require.NoError(t, err)
	english, err := insertExternalLinkLocale(t.Context(), database.connection, shared, locale.English, "Original")
	require.NoError(t, err)
	_, err = insertExternalLinkLocale(t.Context(), database.connection, shared, locale.Ukrainian, "Original")
	require.NoError(t, err)

	return externalLinkLocalesFixture{
		database: database, shared: shared, english: english,
	}
}

func assertExternalLinkLocaleHead(
	t *testing.T, fixture externalLinkLocalesFixture, code locale.Code, title string, version int64,
) {
	t.Helper()

	var (
		actualTitle   string
		actualVersion int64
	)

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT title, row_version
        FROM public.external_link_translations WHERE external_link_id = $1 AND locale = $2`,
		fixture.shared.linkID, string(code)).Scan(&actualTitle, &actualVersion)
	require.NoError(t, err)
	assert.Equal(t, title, actualTitle)
	assert.Equal(t, version, actualVersion)
}

func assertExternalLinkLocaleSharedHead(t *testing.T, fixture externalLinkLocalesFixture) {
	t.Helper()

	var (
		revision pgtype.UUID
		version  int64
		target   string
	)

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT current_revision_id, row_version, target_url::text
        FROM public.external_links WHERE id = $1`, fixture.shared.linkID).Scan(&revision, &version, &target)
	require.NoError(t, err)
	assert.Equal(t, fixture.shared.revisionID, revision)
	assert.EqualValues(t, 1, version)
	assert.Equal(t, externalLinkLocaleTarget, target)
}
