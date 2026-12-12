//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkRestoreAcceptanceRequiresMatchingAuditAndRevision(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name           string
		audit, foreign bool
	}{
		{name: "accepted", audit: true, foreign: false},
		{name: "restore without audit", audit: false, foreign: false},
		{name: "wrong revision", audit: true, foreign: true},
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
                VALUES ($1, 10, $2, sha256('restore'))`, actor, command)
			require.NoError(t, err)

			queries := sqlgen.New(transaction)
			restored, err := queries.RestoreExternalLinkTranslation(ctx, sqlgen.RestoreExternalLinkTranslationParams{
				LinkID: fixture.shared.linkID, Locale: string(locale.English), SourceRevisionID: fixture.english.revisionID,
				ExpectedRevisionID: fixture.english.revisionID, ExpectedVersion: fixture.english.version, ActorID: actor,
				CommandID: command, ChangeID: newAuthorSQLID(t), RevisionID: newAuthorSQLID(t),
			})
			require.NoError(t, err)

			revision := restored.ID
			if scenario.foreign {
				revision = fixture.english.revisionID
			}

			if scenario.audit {
				_, err = transaction.Exec(ctx, `INSERT INTO public.audit_events
                    (id, actor_id, operation_code, action_code, target_type, target_external_link_id,
                        command_id, request_id, metadata)
                    VALUES (uuidv7(), $1, 10, 19, 5, $2, $3, 'restore-test', '{}'::jsonb)`,
					actor, fixture.shared.linkID, command)
				require.NoError(t, err)
			}

			completeExternalLinkRestoreFixture(t, transaction, actor, command, fixture.shared.linkID, revision)

			err = transaction.Commit(ctx)
			if scenario.audit && !scenario.foreign {
				require.NoError(t, err)
				assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 2)

				return
			}

			requireJobSQLState(t, err, "23514")
			assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 1)
		})
	}
}

func completeExternalLinkRestoreFixture(
	t *testing.T, transaction sqlgen.DBTX, actor, command, linkID, revision pgtype.UUID,
) {
	t.Helper()

	result, err := transaction.Exec(t.Context(), `UPDATE public.idempotency_keys SET command_state = 2,
        completed_at = clock_timestamp(), result_external_link_id = $3, result_external_link_locale_revision_id = $4
        WHERE actor_id = $1 AND command_id = $2 AND operation_code = 10`, actor, command, linkID, revision)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.RowsAffected())
}
