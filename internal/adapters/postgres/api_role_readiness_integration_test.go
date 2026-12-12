//go:build integration

package postgres_test

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestAPIRoleReadinessRejectsMissingAndExcessAuthority(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, statement string }{
		{"missing update timestamp grant", "REVOKE UPDATE(updated_at) ON cms_users FROM {role}"},
		{"missing blob digest", "REVOKE SELECT(sha256_digest) ON media_blobs FROM {role}"},
		{"extra blob key", "GRANT SELECT(object_key) ON media_blobs TO {role}"},
		{"missing audit read", "REVOKE SELECT ON audit_events FROM {role}"},
		{"missing attempt read", "REVOKE SELECT(job_id, attempt_number, finished_at, outcome) ON job_attempts FROM {role}"},
		{"extra user authority", "GRANT UPDATE(email) ON cms_users TO {role}"},
		{"missing link bucket update", "REVOKE UPDATE(bucket_id) ON external_link_url_locks FROM {role}"},
		{"missing link history timestamp", "REVOKE SELECT(created_at) ON external_link_revisions FROM {role}"},
		{"missing restore target update", "REVOKE UPDATE(target_url) ON external_links FROM {role}"},
		{"extra link identity update", "GRANT UPDATE(id) ON external_links TO {role}"},
		{"extra job update", "GRANT UPDATE(payload) ON jobs TO {role}"},
		{"missing projection delete", "REVOKE DELETE ON search_documents FROM {role}"},
		{"projection delete grant option", "GRANT DELETE ON search_documents TO {role} WITH GRANT OPTION"},
		{"canonical delete", "GRANT DELETE ON authors TO {role}"},
		{"grant option", "GRANT SELECT ON jobs TO {role} WITH GRANT OPTION"},
		{"schema create", "GRANT CREATE ON SCHEMA public TO {role}"},
		{"database create", "GRANT CREATE ON DATABASE {database} TO {role}"},
		{"database owner", "ALTER DATABASE {database} OWNER TO {role}"},
		{"schema owner", "ALTER SCHEMA public OWNER TO {role}"},
		{"inherited membership", "GRANT pg_read_all_data TO {role}"},
		{"administrative flag", "ALTER ROLE {role} CREATEROLE"},
		{"inherited flag", "ALTER ROLE {role} INHERIT"},
		{"login disabled", "ALTER ROLE {role} NOLOGIN"},
		{"private function",
			"GRANT EXECUTE ON FUNCTION public.fail_owned_job(uuid,uuid,smallint,integer,smallint) TO {role}"},
		{"security definer", "CREATE FUNCTION public.api_canary() RETURNS integer " +
			"LANGUAGE sql SECURITY DEFINER AS 'SELECT 1'"},
		{"owned function", "CREATE FUNCTION public.api_canary() RETURNS integer LANGUAGE sql AS 'SELECT 1'; " +
			"ALTER FUNCTION public.api_canary() OWNER TO {role}"},
		{"sequence privilege", "CREATE SEQUENCE public.api_canary; GRANT USAGE ON SEQUENCE public.api_canary TO {role}"},
		{"unrelated table", "CREATE TABLE public.api_canary(id integer); GRANT SELECT ON public.api_canary TO {role}"},
		{"missing expected column", "ALTER TABLE cms_users DROP COLUMN updated_at"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newAPIRoleFixture(t)
			probe := postgres.NewAPIReadiness(fixture.connection)
			require.NoError(t, probe.Ready(t.Context()))

			statement := strings.ReplaceAll(test.statement, "{role}", pgx.Identifier{fixture.role}.Sanitize())
			databaseName := fixture.database.connection.Config().Database
			statement = strings.ReplaceAll(statement, "{database}", pgx.Identifier{databaseName}.Sanitize())
			_, err := fixture.database.connection.Exec(t.Context(), statement)
			require.NoError(t, err)
			require.Error(t, probe.Ready(t.Context()))
		})
	}
}

func TestAPIRoleReadinessRejectsAdministrativeSessionAssumption(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	require.Error(t, postgres.NewAPIReadiness(fixture.database.connection).Ready(t.Context()))

	for _, mode := range []string{"SET LOCAL ROLE ", "SET LOCAL SESSION AUTHORIZATION "} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			connection := apiRoleConnection(t, fixture.database.address)
			transaction, err := connection.Begin(t.Context())
			require.NoError(t, err)

			defer rollbackProvisionWriter(t, transaction)

			_, err = transaction.Exec(t.Context(), mode+pgx.Identifier{fixture.role}.Sanitize())
			require.NoError(t, err)
			require.Error(t, postgres.NewAPIReadiness(transaction).Ready(t.Context()))
		})
	}
}
