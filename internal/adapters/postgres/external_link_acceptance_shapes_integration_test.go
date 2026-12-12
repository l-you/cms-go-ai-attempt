//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExternalLinkCreationSchemaRejectsInvalidResultAndAuditShapes(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct{ name, statement string }{
		{name: "unknown link operation", statement: `INSERT INTO public.idempotency_keys
            (actor_id, operation_code, command_id, request_hash)
            SELECT actor_id, 12, uuidv7(), request_hash FROM public.idempotency_keys`},
		{name: "link result on a tag operation", statement: `INSERT INTO public.idempotency_keys
            (actor_id, operation_code, command_id, request_hash, result_external_link_id)
            SELECT receipt.actor_id, 7, uuidv7(), receipt.request_hash, link.id
            FROM public.idempotency_keys AS receipt CROSS JOIN public.external_links AS link`},
		{name: "partial link result", statement: `UPDATE public.idempotency_keys SET
            command_state = 2, completed_at = clock_timestamp(),
            result_external_link_id = (SELECT id FROM public.external_links) WHERE operation_code = 9`},
		{name: "unrelated user result", statement: `UPDATE public.idempotency_keys AS receipt SET
            command_state = 2, completed_at = clock_timestamp(), result_external_link_id = link.id,
            result_external_link_global_revision_id = link.current_revision_id,
            result_external_link_locale_revision_id = title.current_revision_id, result_user_id = receipt.actor_id
            FROM public.external_links AS link JOIN public.external_link_translations AS title
                ON title.external_link_id = link.id WHERE receipt.operation_code = 9`},
		{name: "link URI audit payload", statement: `INSERT INTO public.audit_events
            (id, actor_id, operation_code, action_code, target_type,
                target_external_link_id, command_id, request_id, metadata)
            SELECT uuidv7(), receipt.actor_id, 9, 18, 5, link.id, receipt.command_id,
                'refused-link-payload', '{"targetUrl":"https://example.com/private"}'::jsonb
            FROM public.idempotency_keys AS receipt CROSS JOIN public.external_links AS link`},
		{name: "unrelated audit user target", statement: `INSERT INTO public.audit_events
            (id, actor_id, operation_code, action_code, target_type,
                target_external_link_id, target_user_id, command_id, request_id, metadata)
            SELECT uuidv7(), receipt.actor_id, 9, 18, 5, link.id, receipt.actor_id, receipt.command_id,
                'refused-link-user-target', '{}'::jsonb
            FROM public.idempotency_keys AS receipt CROSS JOIN public.external_links AS link`},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixture(t)
			_, err := database.connection.Exec(t.Context(), userFixtureSQL)
			require.NoError(t, err)
			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			writeExternalLinkAcceptanceFixture(t, transaction, externalLinkAcceptanceCase{
				name: "pending link shapes", audit: false, complete: false, wrongCommand: false,
				foreignScope: false, inactiveActor: false, disabledLocale: false,
			})

			_, err = transaction.Exec(t.Context(), scenario.statement)
			requireJobSQLState(t, err, "23514")
			require.NoError(t, transaction.Rollback(t.Context()))
			requireExternalLinkAcceptanceRows(t, database, 0)
		})
	}
}

func TestExternalLinkCreationSchemaRejectsDuplicateAudits(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeExternalLinkAcceptanceFixture(t, transaction, externalLinkAcceptanceCase{
		name: "duplicate link audit", audit: true, complete: false, wrongCommand: false,
		foreignScope: false, inactiveActor: false, disabledLocale: false,
	})

	_, err = transaction.Exec(t.Context(), `INSERT INTO public.audit_events
        (id, actor_id, operation_code, action_code, target_type,
            target_external_link_id, command_id, request_id, metadata)
        SELECT uuidv7(), actor_id, operation_code, action_code, target_type,
            target_external_link_id, command_id, request_id, metadata FROM public.audit_events`)
	requireJobSQLState(t, err, "23505")
	require.NoError(t, transaction.Rollback(t.Context()))
	requireExternalLinkAcceptanceRows(t, database, 0)
}
