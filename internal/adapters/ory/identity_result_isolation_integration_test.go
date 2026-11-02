//go:build integration

package ory_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIdentityJobApplyFunctionIsNotPublic(t *testing.T) {
	t.Parallel()

	assertAPIJobFunctionDenied(t,
		"public.apply_provision_identity_result(uuid,uuid,integer,uuid,text,smallint,uuid)",
		`SELECT public.apply_provision_identity_result(
  '017f22e2-79b0-7cc3-98c4-dc0c0c07398f', '017f22e2-79b0-7cc3-98c4-dc0c0c073980', 1,
  '017f22e2-79b0-7cc3-98c4-dc0c0c073981', 'editor@example.test', 2::smallint,
  '880052ae-d32c-4b56-b82d-0dc711080910')`)
}

func TestJobFailureFunctionIsNotPublic(t *testing.T) {
	t.Parallel()

	assertAPIJobFunctionDenied(t, "public.fail_owned_job(uuid,uuid,smallint,integer,smallint)",
		`SELECT public.fail_owned_job(
  '017f22e2-79b0-7cc3-98c4-dc0c0c07398f', '017f22e2-79b0-7cc3-98c4-dc0c0c073980',
  9::smallint, 1, 2::smallint)`)
}

func assertAPIJobFunctionDenied(t *testing.T, signature, statement string) {
	t.Helper()

	database := createFixtureDatabase(t)
	connection, err := pgx.Connect(t.Context(), database.apiURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	var permitted bool

	err = connection.QueryRow(t.Context(), "SELECT has_function_privilege(current_user, $1, 'EXECUTE')",
		signature).Scan(&permitted)
	require.NoError(t, err)
	assert.False(t, permitted)

	_, err = connection.Exec(t.Context(), statement)
	require.Error(t, err)

	var denied *pgconn.PgError

	require.ErrorAs(t, err, &denied)
	assert.Equal(t, "42501", denied.Code)
}

func TestJobRetryFunctionIsNotPublic(t *testing.T) {
	t.Parallel()

	assertAPIJobFunctionDenied(t, "public.reschedule_owned_job(uuid,uuid,smallint,integer,integer,integer)",
		`SELECT public.reschedule_owned_job(
  '017f22e2-79b0-7cc3-98c4-dc0c0c07398f', '017f22e2-79b0-7cc3-98c4-dc0c0c073980',
  9::smallint, 1, 1000, 0)`)
}
