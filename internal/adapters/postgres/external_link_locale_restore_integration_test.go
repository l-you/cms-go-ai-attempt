//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkLocaleRestoreRequiresExactEntityLocaleAndFields(t *testing.T) {
	t.Parallel()

	fixture := newExternalLinkLocalesFixture(t)
	database := fixture.database.connection
	foreign, err := insertExternalLinkSchema(t.Context(), database, "https://example.com/foreign-title")
	require.NoError(t, err)
	_, err = insertExternalLinkLocale(t.Context(), database, foreign, locale.English, "Changed")
	require.NoError(t, err)

	var absent pgtype.UUID

	input := externalLinkLocaleInput{
		linkID: fixture.shared.linkID, code: locale.Ukrainian, title: "Changed", source: absent,
	}
	ukrainian, err := writeExternalLinkLocale(t.Context(), database, input)
	require.NoError(t, err)
	assert.EqualValues(t, 2, ukrainian.version)

	input.code, input.source = locale.English, foreign.changeID
	_, err = writeExternalLinkLocale(t.Context(), database, input)
	requireJobSQLState(t, err, "23514")

	input.source = ukrainian.changeID
	_, err = writeExternalLinkLocale(t.Context(), database, input)
	requireJobSQLState(t, err, "23514")

	input.source = fixture.english.changeID
	_, err = writeExternalLinkLocale(t.Context(), database, input)
	requireJobSQLState(t, err, "23514")

	input.title = "Original"
	restored, err := writeExternalLinkLocale(t.Context(), database, input)
	require.NoError(t, err)
	assert.NotEqual(t, fixture.english.revisionID, restored.revisionID)
	assert.EqualValues(t, 2, restored.version)
	assertExternalLinkLocaleHead(t, fixture, locale.Ukrainian, "Changed", 2)
	assertExternalLinkLocaleSharedHead(t, fixture)
}

func TestExternalLinkLocaleRestoreLeavesOtherHeadsAndRejectsSharedSources(t *testing.T) {
	t.Parallel()

	fixture := newExternalLinkLocalesFixture(t)

	var absent pgtype.UUID

	input := externalLinkLocaleInput{
		linkID: fixture.shared.linkID, code: locale.English, title: "English locale edit", source: absent,
	}
	_, err := writeExternalLinkLocale(t.Context(), fixture.database.connection, input)
	require.NoError(t, err)

	input.source, input.title = fixture.english.changeID, "Original"
	restored, err := writeExternalLinkLocale(t.Context(), fixture.database.connection, input)
	require.NoError(t, err)
	assert.EqualValues(t, 3, restored.version)
	assertExternalLinkLocaleHead(t, fixture, locale.Ukrainian, "Original", 1)
	assertExternalLinkLocaleSharedHead(t, fixture)

	shared, err := writeExternalLinkShared(t.Context(), fixture.database.connection, externalLinkSharedInput{
		linkID: fixture.shared.linkID, source: absent, target: "https://example.com/changed-shared",
		action: application.MetadataUpdate, retired: false,
	})
	require.NoError(t, err)

	input.source = shared.changeID
	_, err = writeExternalLinkLocale(t.Context(), fixture.database.connection, input)
	requireJobSQLState(t, err, "23514")
	assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 3)
}

func TestExternalLinkLocaleRestoreCannotUseFutureVersion(t *testing.T) {
	t.Parallel()

	fixture := newExternalLinkLocalesFixture(t)
	transaction, err := fixture.database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	var future pgtype.UUID

	err = transaction.QueryRow(t.Context(), `INSERT INTO public.metadata_changes
        (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 3, 2, 1, gen_random_uuid()) RETURNING id`, acceptanceActorID).Scan(&future)
	require.NoError(t, err)
	_, err = writeExternalLinkLocale(t.Context(), transaction, externalLinkLocaleInput{
		linkID: fixture.shared.linkID, code: locale.English, title: "Future", source: future,
	})
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), `WITH head AS (
        UPDATE public.external_link_translations SET row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE external_link_id = $1 AND locale = 'en-US'
        RETURNING current_revision_id, row_version, title
    ) INSERT INTO public.external_link_translation_revisions
        (id, external_link_id, locale, row_version, change_id, title)
    SELECT current_revision_id, $1, 'en-US', row_version, $2, title FROM head`, fixture.shared.linkID, future)
	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	requireJobSQLState(t, err, "23514")
	require.NoError(t, transaction.Rollback(t.Context()))
	assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 1)
	assertExternalLinkLocaleHead(t, fixture, locale.Ukrainian, "Original", 1)
	assertExternalLinkLocaleSharedHead(t, fixture)
}
