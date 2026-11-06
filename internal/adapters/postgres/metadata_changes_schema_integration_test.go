//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const metadataChangeInsert = `INSERT INTO public.metadata_changes
    (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
    VALUES (uuidv7(), $1, $2, $3, $4, $5, $6)`

func TestMetadataChangeSchemaAcceptsRestoreAndImport(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	connection := database.connection
	_, err := connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	var sourceID string

	err = connection.QueryRow(t.Context(), metadataChangeInsert+" RETURNING id::text",
		acceptanceActorID, 1, 1, 3, acceptanceCommandID, nil).Scan(&sourceID)
	require.NoError(t, err)

	_, err = connection.Exec(t.Context(), metadataChangeInsert, acceptanceActorID, 1, 3, 1, acceptanceCommandID, sourceID)
	require.NoError(t, err)

	_, err = connection.Exec(t.Context(), metadataChangeInsert, acceptanceActorID, 2, 1, 1, acceptanceCommandID, nil)
	require.NoError(t, err)

	var linked int

	err = connection.QueryRow(t.Context(), `SELECT count(*) FROM public.metadata_changes AS restored
	    JOIN public.metadata_changes AS source ON restored.restored_from_change_id = source.id
	    WHERE restored.action = 3 AND source.origin = 3 AND source.id = $1`, sourceID).Scan(&linked)
	require.NoError(t, err)
	assert.Equal(t, 1, linked)
}

func TestMetadataChangeSchemaRejectsMalformedRows(t *testing.T) {
	t.Parallel()

	const (
		absentID       = "019aa8f1-0000-7000-8000-000000000001"
		checkViolation = "23514"
	)

	for _, test := range []struct {
		name    string
		actor   string
		subject int16
		action  int16
		origin  int16
		command string
		state   string
	}{
		{"unknown actor", absentID, 1, 1, 1, acceptanceCommandID, "23503"},
		{"unknown subject", acceptanceActorID, 0, 1, 1, acceptanceCommandID, checkViolation},
		{"unknown action", acceptanceActorID, 1, 5, 1, acceptanceCommandID, checkViolation},
		{"unknown origin", acceptanceActorID, 1, 1, 0, acceptanceCommandID, checkViolation},
		{"AI before provenance exists", acceptanceActorID, 1, 1, 2, acceptanceCommandID, checkViolation},
		{"import update", acceptanceActorID, 1, 2, 3, acceptanceCommandID, checkViolation},
		{"missing restore source", acceptanceActorID, 1, 3, 1, acceptanceCommandID, checkViolation},
		{"nil command", acceptanceActorID, 1, 1, 1, "00000000-0000-0000-0000-000000000000", checkViolation},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := metadataChangeFixture(t)
			_, err := transaction.Exec(t.Context(), metadataChangeInsert,
				test.actor, test.subject, test.action, test.origin, test.command, nil)
			requireJobSQLState(t, err, test.state)
		})
	}
}

func TestMetadataChangeSchemaRejectsMutationAndInvalidProvenance(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name  string
		sql   string
		state string
	}{
		{"update", "UPDATE public.metadata_changes SET created_at = now() WHERE id = $1", "23514"},
		{"delete", "DELETE FROM public.metadata_changes WHERE id = $1", "23514"},
		{"duplicate command", "INSERT INTO public.metadata_changes " +
			"SELECT uuidv7(), actor_id, subject_kind, action, origin, command_id, NULL, now() " +
			"FROM public.metadata_changes WHERE id = $1", "23505"},
		{"cross-subject restore", "INSERT INTO public.metadata_changes " +
			"SELECT uuidv7(), actor_id, 2, 3, 1, gen_random_uuid(), id, now() " +
			"FROM public.metadata_changes WHERE id = $1", "23503"},
		{"non-v7 ID", "INSERT INTO public.metadata_changes " +
			"SELECT gen_random_uuid(), actor_id, subject_kind, 2, 1, gen_random_uuid(), NULL, now() " +
			"FROM public.metadata_changes WHERE id = $1", "23514"},
		{"infinite time", "INSERT INTO public.metadata_changes " +
			"SELECT uuidv7(), actor_id, subject_kind, 2, 1, gen_random_uuid(), NULL, 'infinity'::timestamptz " +
			"FROM public.metadata_changes WHERE id = $1", "23514"},
		{"source on update", "INSERT INTO public.metadata_changes " +
			"SELECT uuidv7(), actor_id, subject_kind, 2, 1, gen_random_uuid(), id, now() " +
			"FROM public.metadata_changes WHERE id = $1", "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			transaction := metadataChangeFixture(t)

			var sourceID string

			err := transaction.QueryRow(t.Context(), metadataChangeInsert+" RETURNING id::text",
				acceptanceActorID, 1, 1, 1, acceptanceCommandID, nil).Scan(&sourceID)
			require.NoError(t, err)

			_, err = transaction.Exec(t.Context(), test.sql, sourceID)
			requireJobSQLState(t, err, test.state)
		})
	}
}

func TestMetadataChangeSchemaRejectsRestoreCycle(t *testing.T) {
	t.Parallel()

	transaction := metadataChangeFixture(t)
	_, err := transaction.Exec(t.Context(), `WITH pair AS MATERIALIZED (SELECT uuidv7() a, uuidv7() b)
	    INSERT INTO public.metadata_changes
        (id, actor_id, subject_kind, action, origin, command_id, restored_from_change_id)
	    SELECT a, $1::uuid, 1, 3, 1, gen_random_uuid(), b FROM pair
	    UNION ALL
	    SELECT b, $1::uuid, 1, 3, 1, gen_random_uuid(), a FROM pair`, acceptanceActorID)
	requireJobSQLState(t, err, "23503")
}

func metadataChangeFixture(t *testing.T) localeTestTransaction {
	t.Helper()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	return transaction
}

func TestMetadataChangeSchemaRejectsTruncate(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), "TRUNCATE public.metadata_changes CASCADE")
	requireJobSQLState(t, err, "23514")
}
