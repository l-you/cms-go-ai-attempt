//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

type externalLinkAcceptanceCase struct {
	name                                        string
	audit, complete, wrongCommand, foreignScope bool
	inactiveActor, disabledLocale               bool
}

func writeExternalLinkAcceptanceFixture(t *testing.T, transaction pgx.Tx, scenario externalLinkAcceptanceCase) {
	t.Helper()

	shared, err := insertExternalLinkSchema(t.Context(), transaction, "https://example.com/accepted-link")
	require.NoError(t, err)
	localized, err := insertExternalLinkLocale(t.Context(), transaction, shared, locale.Ukrainian, "Назва посилання")
	require.NoError(t, err)

	var command pgtype.UUID

	err = transaction.QueryRow(t.Context(),
		"SELECT command_id FROM public.metadata_changes WHERE id = $1", shared.changeID).Scan(&command)
	require.NoError(t, err)

	if scenario.wrongCommand {
		command = newAuthorSQLID(t)
	}

	_, err = transaction.Exec(t.Context(), `INSERT INTO public.idempotency_keys
        (actor_id, operation_code, command_id, request_hash)
        VALUES ($1, 9, $2, $3)`, acceptanceActorID, command, make([]byte, 32))
	require.NoError(t, err)

	if scenario.foreignScope {
		foreign, insertErr := insertExternalLinkSchema(t.Context(), transaction, "https://example.com/foreign-accepted-link")
		require.NoError(t, insertErr)

		localized, err = insertExternalLinkLocale(t.Context(), transaction, foreign, locale.Ukrainian, "Назва посилання")
		require.NoError(t, err)
	}

	if scenario.audit {
		_, err = transaction.Exec(t.Context(), `INSERT INTO public.audit_events
            (id, actor_id, operation_code, action_code, target_type,
                target_external_link_id, command_id, request_id, metadata)
            VALUES (uuidv7(), $1, 9, 18, 5, $2, $3, 'external-link-acceptance', '{}'::jsonb)`,
			acceptanceActorID, shared.linkID, command)
		require.NoError(t, err)
	}

	if scenario.complete {
		_, err = transaction.Exec(t.Context(), `UPDATE public.idempotency_keys
            SET command_state = 2, completed_at = clock_timestamp(), result_external_link_id = $2,
                result_external_link_global_revision_id = $3, result_external_link_locale_revision_id = $4
            WHERE actor_id = $1 AND operation_code = 9 AND command_id = $5`,
			acceptanceActorID, shared.linkID, shared.revisionID, localized.revisionID, command)
		require.NoError(t, err)
	}

	if scenario.inactiveActor {
		_, err = transaction.Exec(t.Context(), "UPDATE public.cms_users SET active = false WHERE id = $1", acceptanceActorID)
		require.NoError(t, err)
	}
}

func requireExternalLinkAcceptanceRows(t *testing.T, database acceptanceDatabaseFixture, expected int64) {
	t.Helper()

	var count int64

	err := database.connection.QueryRow(t.Context(), `SELECT count(*) FROM (
        SELECT id FROM public.external_links UNION ALL
        SELECT id FROM public.external_link_revisions UNION ALL
        SELECT external_link_id FROM public.external_link_translations UNION ALL
        SELECT id FROM public.external_link_translation_revisions UNION ALL
        SELECT id FROM public.metadata_changes UNION ALL
        SELECT command_id FROM public.idempotency_keys UNION ALL
        SELECT id FROM public.audit_events
    ) AS retained_rows`).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, expected, count)
}
