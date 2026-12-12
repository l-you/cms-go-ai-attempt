//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkWriteAcceptanceBindsAuditAndEnabledLocale(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name     string
		audit    int
		disabled bool
	}{
		{name: "title edit accepted", audit: 21, disabled: false},
		{name: "title edit without audit", audit: 0, disabled: false},
		{name: "title edit with locale addition audit", audit: 22, disabled: false},
		{name: "locale disabled before commit", audit: 21, disabled: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			fixture := newExternalLinkLocalesFixture(t)
			ctx := t.Context()
			transaction, err := fixture.database.connection.Begin(ctx)
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			actor := externalLinkCreateSQLParams(t, externalLinkLocaleTarget).ActorID
			command := newAuthorSQLID(t)
			_, err = transaction.Exec(ctx, `INSERT INTO public.idempotency_keys
                (actor_id, operation_code, command_id, request_hash)
                VALUES ($1, 11, $2, sha256('write'))`, actor, command)
			require.NoError(t, err)

			queries := sqlgen.New(transaction)
			saved, err := queries.SaveExternalLinkTitle(ctx, sqlgen.SaveExternalLinkTitleParams{
				LinkID: fixture.shared.linkID, Locale: string(locale.English), Title: externalLinkSQLTitle,
				ExpectedRevisionID: fixture.english.revisionID, ExpectedVersion: fixture.english.version,
				ActorID: actor, CommandID: command, ChangeID: newAuthorSQLID(t), RevisionID: newAuthorSQLID(t),
			})
			require.NoError(t, err)

			if scenario.audit != 0 {
				_, err = transaction.Exec(ctx, `INSERT INTO public.audit_events
                    (id, actor_id, operation_code, action_code, target_type, target_external_link_id,
                        command_id, request_id, metadata)
                    VALUES (uuidv7(), $1, 11, $2, 5, $3, $4, 'link-write-test', '{}'::jsonb)`,
					actor, scenario.audit, fixture.shared.linkID, command)
				require.NoError(t, err)
			}

			if scenario.disabled {
				_, err = transaction.Exec(ctx, "UPDATE public.locales SET is_default = false, enabled = false WHERE code = 'en-US'")
				require.NoError(t, err)
			}

			_, err = transaction.Exec(ctx, `UPDATE public.idempotency_keys SET command_state = 2,
                completed_at = clock_timestamp(), result_external_link_id = $3,
                result_external_link_locale_revision_id = $4
                WHERE actor_id = $1 AND command_id = $2 AND operation_code = 11`,
				actor, command, fixture.shared.linkID, saved.ID)
			require.NoError(t, err)

			err = transaction.Commit(ctx)
			if scenario.audit == 21 && !scenario.disabled {
				require.NoError(t, err)
				assertExternalLinkLocaleHead(t, fixture, locale.English, externalLinkSQLTitle, 2)

				return
			}

			requireJobSQLState(t, err, "23514")
			assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 1)
		})
	}
}
