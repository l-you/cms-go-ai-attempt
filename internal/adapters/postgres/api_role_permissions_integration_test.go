//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestAPIRoleDeniesWorkerHistoryAuthorityAndPersistentDDL(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	require.NoError(t, postgres.NewAPIReadiness(fixture.connection).Ready(t.Context()))

	for _, test := range []struct{ name, statement string }{
		{"replace external identity", "UPDATE cms_users SET ory_identity_id = gen_random_uuid() WHERE false"},
		{"replace mapping email", "UPDATE cms_users SET email = 'altered@example.test' WHERE false"},
		{"insert mapping", "INSERT INTO cms_users DEFAULT VALUES"},
		{"delete mapping", "DELETE FROM cms_users WHERE false"},
		{"read unneeded mapping columns", "SELECT updated_at FROM cms_users WHERE false"},
		{"change payload", "UPDATE jobs SET payload = '{}'::jsonb WHERE false"},
		{"change job state", "UPDATE jobs SET job_state = 2 WHERE false"},
		{"delete jobs", "DELETE FROM jobs WHERE false"},
		{"insert worker claims", "INSERT INTO job_attempts DEFAULT VALUES"},
		{"update attempts", "UPDATE job_attempts SET outcome = 3 WHERE false"},
		{"read leases", "SELECT lease_owner FROM job_attempts WHERE false"},
		{"read dispatch", "SELECT dispatched_at FROM job_attempts WHERE false"},
		{"read provider request", "SELECT provider_request_id FROM job_attempts WHERE false"},
		{"delete attempts", "DELETE FROM job_attempts WHERE false"},
		{"change ledger hash", "UPDATE idempotency_keys SET request_hash = decode('00', 'hex') WHERE false"},
		{"change ledger actor", "UPDATE idempotency_keys SET actor_id = NULL WHERE false"},
		{"delete ledger", "DELETE FROM idempotency_keys WHERE false"},
		{"truncate ledger", "TRUNCATE idempotency_keys"},
		{"update audit", "UPDATE audit_events SET request_id = 'forged' WHERE false"},
		{"delete audit", "DELETE FROM audit_events WHERE false"},
		{"truncate audit", "TRUNCATE audit_events"},
		{"forge revision", "UPDATE atlas_schema_revisions.atlas_schema_revisions SET applied = 0 WHERE false"},
		{"read password catalog", "SELECT rolpassword FROM pg_authid WHERE false"},
		{"persistent DDL", "CREATE TABLE public.api_forbidden(id integer)"},
		{"schema DDL", "CREATE SCHEMA api_forbidden"},
		{"disable invariants", "ALTER TABLE jobs DISABLE TRIGGER ALL"},
		{"elevate role", "ALTER ROLE " + pgx.Identifier{fixture.role}.Sanitize() + " SUPERUSER"},
		{"assume administrator", "SET LOCAL ROLE " + pgx.Identifier{fixture.administrator.Config().User}.Sanitize()},
		{"apply private identity result",
			"SELECT public.apply_provision_identity_result('017f22e2-79b0-7cc3-98c4-dc0c0c07398f', " +
				"'017f22e2-79b0-7cc3-98c4-dc0c0c073990', 1, '880052ae-d32c-4b56-b82d-0dc711080910', " +
				"'fixture@example.test', 2::smallint, '017f22e2-79b0-7cc3-98c4-dc0c0c073991')"},
		{"fail private job", "SELECT public.fail_owned_job('017f22e2-79b0-7cc3-98c4-dc0c0c07398f', " +
			"'017f22e2-79b0-7cc3-98c4-dc0c0c073990', 9::smallint, 1, 3::smallint)"},
		{"retry private job", "SELECT public.reschedule_owned_job('017f22e2-79b0-7cc3-98c4-dc0c0c07398f', " +
			"'017f22e2-79b0-7cc3-98c4-dc0c0c073990', 9::smallint, 1, 1000, 0)"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			connection := apiRoleConnection(t, fixture.address)
			transaction, err := connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			_, err = transaction.Exec(t.Context(), test.statement)

			var denied *pgconn.PgError

			require.ErrorAs(t, err, &denied)
			assert.Equal(t, "42501", denied.Code)
		})
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		assert.NoError(t, postgres.NewAPIReadiness(fixture.connection).Ready(ctx))
	})
}

func TestAPIRoleActorLockRequiresMappingUpdateGrant(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	_, err := fixture.database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	actor, err := identifier.Parse(acceptanceActorID)
	require.NoError(t, err)

	parameter := pgtype.UUID{Bytes: actor.Bytes(), Valid: true}
	row, err := sqlgen.New(fixture.connection).LockProvisionActor(t.Context(), parameter)
	require.NoError(t, err)
	assert.Equal(t, actor.Bytes(), row.ID.Bytes)

	_, err = fixture.database.connection.Exec(t.Context(),
		"REVOKE UPDATE(active, user_role, updated_at) ON cms_users FROM "+pgx.Identifier{fixture.role}.Sanitize())
	require.NoError(t, err)
	require.Error(t, postgres.NewAPIReadiness(fixture.connection).Ready(t.Context()))
	_, err = sqlgen.New(fixture.connection).LockProvisionActor(t.Context(), parameter)
	requireJobSQLState(t, err, "42501")
}

func TestAPIRoleProbePreservesOperatorTemporaryTablePolicy(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	transaction, err := fixture.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(t.Context(), "CREATE TEMP TABLE api_temporary_canary(id integer) ON COMMIT DROP")
	require.NoError(t, err)
	require.NoError(t, postgres.NewAPIReadiness(transaction).Ready(t.Context()))
}
