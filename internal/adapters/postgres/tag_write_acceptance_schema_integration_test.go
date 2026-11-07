//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type tagWriteScenario struct {
	name      string
	locale    locale.Code
	action    int16
	add       bool
	unchanged bool
	audit     bool
	search    bool
	accepted  bool
}

func TestTagWriteAcceptanceRequiresCompleteBundle(t *testing.T) {
	t.Parallel()

	for _, scenario := range []tagWriteScenario{
		{name: "shared edit", locale: "", action: 2, add: false, unchanged: false, audit: true, search: true, accepted: true},
		{name: "shared restore", locale: "", action: 3, add: false, unchanged: false,
			audit: true, search: true, accepted: true},
		{name: "retirement", locale: "", action: 4, add: false, unchanged: false, audit: true, search: true, accepted: true},
		{name: "locale edit", locale: locale.English, action: 2, add: false, unchanged: false,
			audit: true, search: true, accepted: true},
		{name: "locale restore", locale: locale.English, action: 3, add: false, unchanged: false,
			audit: true, search: true, accepted: true},
		{name: "locale add", locale: locale.Ukrainian, action: 2, add: true, unchanged: false,
			audit: true, search: true, accepted: true},
		{name: "missing write audit", locale: "", action: 2, add: false, unchanged: false,
			audit: false, search: true, accepted: false},
		{name: "stale shared search", locale: "", action: 2, add: false, unchanged: false,
			audit: true, search: false, accepted: false},
		{name: "stale locale search", locale: locale.English, action: 2, add: false, unchanged: false,
			audit: true, search: false, accepted: false},
		{name: "retirement leaves search", locale: "", action: 4, add: false, unchanged: false,
			audit: true, search: false, accepted: false},
		{name: "unchanged has audit", locale: "", action: 2, add: false, unchanged: true,
			audit: true, search: false, accepted: false},
		{name: "unchanged shared", locale: "", action: 2, add: false, unchanged: true,
			audit: false, search: false, accepted: true},
		{name: "unchanged locale", locale: locale.English, action: 2, add: false, unchanged: true,
			audit: false, search: false, accepted: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database, tag := newTagSearchFixture(t)
			_, err := sqlgen.New(database.connection).RefreshTagSearchDocuments(t.Context(),
				sqlgen.RefreshTagSearchDocumentsParams{TagID: tag.tagID, Locale: pgtype.Text{String: "", Valid: false}})
			require.NoError(t, err)
			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			writeTagAcceptanceFixture(t, transaction, tag, scenario)
			err = transaction.Commit(t.Context())

			if scenario.accepted {
				require.NoError(t, err)
			} else {
				requireJobSQLState(t, err, "23514")
			}
		})
	}
}

func writeTagAcceptanceFixture(t *testing.T, transaction pgx.Tx, tag tagSchemaFixture, scenario tagWriteScenario) {
	t.Helper()

	commandID := newAuthorSQLID(t)
	_, err := transaction.Exec(t.Context(), `INSERT INTO public.idempotency_keys
        (actor_id, operation_code, command_id, request_hash)
        VALUES ($1, 8, $2, sha256('tag write acceptance'::bytea))`, acceptanceActorID, commandID)
	require.NoError(t, err)

	revisionID := tag.globalID
	if scenario.locale != "" {
		revisionID = tag.localID
	}

	if !scenario.unchanged {
		revisionID = persistTagWriteFixture(t, transaction, tag, scenario, commandID)
	}

	if scenario.search {
		_, err = sqlgen.New(transaction).RefreshTagSearchDocuments(t.Context(), sqlgen.RefreshTagSearchDocumentsParams{
			TagID: tag.tagID, Locale: pgtype.Text{String: string(scenario.locale), Valid: scenario.locale != ""},
		})
		require.NoError(t, err)
	}

	if scenario.audit {
		writeTagAuditFixture(t, transaction, tag, scenario, commandID)
	}

	var shared, localized pgtype.UUID

	if scenario.locale == "" {
		shared = revisionID
	} else {
		localized = revisionID
	}

	_, err = transaction.Exec(t.Context(), `UPDATE public.idempotency_keys SET command_state = 2,
        completed_at = clock_timestamp(), result_tag_id = $1, result_tag_global_revision_id = $2,
        result_tag_locale_revision_id = $3, tag_write_unchanged = $4
        WHERE actor_id = $5 AND operation_code = 8 AND command_id = $6`,
		tag.tagID, shared, localized, scenario.unchanged, acceptanceActorID, commandID)
	require.NoError(t, err)
}

func persistTagWriteFixture(
	t *testing.T, transaction pgx.Tx, tag tagSchemaFixture, scenario tagWriteScenario, commandID pgtype.UUID,
) pgtype.UUID {
	t.Helper()

	changeID, revisionID := newAuthorSQLID(t), newAuthorSQLID(t)

	var source pgtype.UUID

	if scenario.action == 3 {
		source = tag.changeID
	}

	_, err := transaction.Exec(t.Context(), `INSERT INTO public.metadata_changes
        (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id, command_scope)
        VALUES ($1, $2, 2, $3, 1, $4, $5, 3)`,
		changeID, acceptanceActorID, scenario.action, commandID, source)
	require.NoError(t, err)

	if scenario.locale == "" {
		_, err = transaction.Exec(t.Context(), `WITH head AS (
            UPDATE public.tags SET row_version = row_version + 1, current_revision_id = $2,
                updated_at = statement_timestamp(),
                deleted_at = CASE WHEN $3::smallint = 4 THEN statement_timestamp() ELSE NULL END
            WHERE id = $1 RETURNING id, identifier, row_version, deleted_at
        )
        INSERT INTO public.tag_revisions (id, tag_id, row_version, change_id, identifier, deleted_at)
        SELECT $2, id, row_version, $4, identifier, deleted_at FROM head`,
			tag.tagID, revisionID, scenario.action, changeID)
	} else {
		persistTagLocaleFixture(t, transaction, tag, scenario, revisionID, changeID)
	}

	require.NoError(t, err)

	return revisionID
}

func persistTagLocaleFixture(
	t *testing.T, transaction pgx.Tx, tag tagSchemaFixture, scenario tagWriteScenario, revisionID, changeID pgtype.UUID,
) {
	t.Helper()

	var err error

	if scenario.add {
		_, err = transaction.Exec(t.Context(), `INSERT INTO public.tag_translations
            (tag_id, locale, title, origin, row_version, current_revision_id) VALUES ($1, $2, 'Added', 1, 1, $3)`,
			tag.tagID, string(scenario.locale), revisionID)
	} else {
		_, err = transaction.Exec(t.Context(), `UPDATE public.tag_translations
            SET row_version = row_version + 1, current_revision_id = $3
            WHERE tag_id = $1 AND locale = $2`, tag.tagID, string(scenario.locale), revisionID)
	}

	require.NoError(t, err)
	_, err = transaction.Exec(t.Context(), `INSERT INTO public.tag_translation_revisions
        (id, tag_id, locale, row_version, change_id, title)
        SELECT current_revision_id, tag_id, locale, row_version, $3, title FROM public.tag_translations
        WHERE tag_id = $1 AND locale = $2`, tag.tagID, string(scenario.locale), changeID)
	require.NoError(t, err)
}

func writeTagAuditFixture(
	t *testing.T, transaction pgx.Tx, tag tagSchemaFixture, scenario tagWriteScenario, commandID pgtype.UUID,
) {
	t.Helper()

	action := int16(10) + scenario.action
	if scenario.locale != "" {
		action += 4

		if scenario.add {
			action = 15
		}
	}

	_, err := transaction.Exec(t.Context(), `INSERT INTO public.audit_events
        (id, actor_id, operation_code, action_code, target_type, target_tag_id, command_id, request_id, metadata)
        VALUES (uuidv7(), $1, 8, $2, 4, $3, $4, 'tag-write-fixture', '{}'::jsonb)`,
		acceptanceActorID, action, tag.tagID, commandID)
	require.NoError(t, err)
}
