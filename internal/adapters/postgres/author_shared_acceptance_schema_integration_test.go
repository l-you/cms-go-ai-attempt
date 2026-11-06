//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestAuthorSharedAcceptanceRequiresAuditAndProjection(t *testing.T) {
	t.Parallel()

	for _, scenario := range []struct {
		name   string
		audit  bool
		search bool
	}{
		{name: "complete", audit: true, search: true},
		{name: "missing shared audit", audit: false, search: true},
		{name: "stale projection", audit: true, search: false},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			t.Parallel()

			database, initial := createAuthorForTranslationAcceptance(t)
			transaction, err := database.connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			writeAuthorSharedFixture(t, transaction, initial, newAuthorSQLID(t), scenario.audit, scenario.search)

			err = transaction.Commit(t.Context())
			if scenario.audit && scenario.search {
				require.NoError(t, err)
			} else {
				requireJobSQLState(t, err, "23514")
			}
		})
	}
}

func writeAuthorSharedFixture(
	t *testing.T, transaction pgx.Tx, initial sqlgen.CreateAuthorWithInitialTranslationParams,
	commandID pgtype.UUID, audit, search bool,
) {
	t.Helper()

	revisionID, changeID := newAuthorSQLID(t), newAuthorSQLID(t)
	claimSharedAuthorFixture(t, transaction, initial.ActorID, commandID)

	_, err := transaction.Exec(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id, command_scope)
        VALUES ($1, $2, 1, 2, 1, $3, 2) RETURNING id
    ), head AS (
        UPDATE public.authors SET slug = 'edited-shared', row_version = 2, current_revision_id = $4,
            updated_at = statement_timestamp() WHERE id = $5
        RETURNING id, slug, user_id, avatar_id
    )
    INSERT INTO public.author_revisions (id, author_id, row_version, change_id, slug, user_id, avatar_id)
    SELECT $4, head.id, 2, change.id, head.slug, head.user_id, head.avatar_id FROM head CROSS JOIN change`,
		changeID, initial.ActorID, commandID, revisionID, initial.AuthorID)
	require.NoError(t, err)

	if search {
		refreshAuthorSchemaProjection(t, sqlgen.New(transaction), initial)
	}

	if audit {
		_, err = transaction.Exec(t.Context(), `INSERT INTO public.audit_events
            (id, actor_id, operation_code, action_code, target_type, target_author_id, command_id, request_id, metadata)
            VALUES (uuidv7(), $1, 6, 8, 3, $2, $3, 'shared-acceptance', '{}'::jsonb)`,
			initial.ActorID, initial.AuthorID, commandID)
		require.NoError(t, err)
	}

	_, err = transaction.Exec(t.Context(), `UPDATE public.idempotency_keys
        SET command_state = 2, completed_at = clock_timestamp(),
            result_author_id = $1, result_author_global_revision_id = $2
        WHERE actor_id = $3 AND operation_code = 6 AND command_id = $4`,
		initial.AuthorID, revisionID, initial.ActorID, commandID)
	require.NoError(t, err)
}

func TestAuthorSharedAcceptanceKeepsLocalizedReceipts(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationAcceptanceAt(t, acceptanceBeforeAuthorShared)
	requireAuthorFixtureSchema(t, database.connection, "20261106001000")

	localized, err := commitAuthorTranslationBundle(t, database, initial, translationEditBundle)
	require.NoError(t, err)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261106001100")

	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	writeAuthorSharedFixture(t, transaction, initial, localized.CommandID, true, true)
	require.NoError(t, transaction.Commit(t.Context()))
	assertAuthorTranslationReceipt(t, database, localized)
}

func TestAuthorSharedAcceptanceKeepsUnchangedHead(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationAcceptance(t)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	commandID := newAuthorSQLID(t)
	claimSharedAuthorFixture(t, transaction, initial.ActorID, commandID)

	_, err = transaction.Exec(t.Context(), `UPDATE public.idempotency_keys
        SET command_state = 2, completed_at = clock_timestamp(), author_shared_unchanged = true,
            result_author_id = $1, result_author_global_revision_id = $2
        WHERE actor_id = $3 AND operation_code = 6 AND command_id = $4`,
		initial.AuthorID, initial.GlobalRevisionID, initial.ActorID, commandID)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(t.Context()))
}

func claimSharedAuthorFixture(t *testing.T, transaction pgx.Tx, actorID, commandID pgtype.UUID) {
	t.Helper()

	_, err := transaction.Exec(t.Context(), `INSERT INTO public.idempotency_keys
        (actor_id, operation_code, command_id, request_hash)
        VALUES ($1, 6, $2, sha256('shared author acceptance'::bytea))`, actorID, commandID)
	require.NoError(t, err)
}
