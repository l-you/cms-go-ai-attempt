//go:build integration

package postgres_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProvisionAcceptanceSchemaRejectsInvalidKeyFields(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, change, code string }{
		{"unknown operation", "operation_code = 32767", "23514"},
		{"nil command", "command_id = '00000000-0000-0000-0000-000000000000'::uuid", "23514"},
		{"short hash", "request_hash = decode('00', 'hex')", "23514"},
		{"missing hash", "request_hash = NULL", "23502"},
		{"unknown state", "command_state = 3", "23514"},
		{"missing receipt", "command_state = 2", "23514"},
		{"infinite creation", "created_at = 'infinity'::timestamptz", "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newAcceptanceSchemaFixture(t, true, true)
			fixture.claim(t, fixture.hash[:])

			columns := []string{"actor_id", "operation_code", "command_id", "request_hash", "command_state", "created_at"}
			values := append([]string(nil), columns...)
			values[2] = "uuidv7()"
			column, expression, found := strings.Cut(test.change, " = ")
			require.True(t, found)

			for index, name := range columns {
				if name == column {
					values[index] = expression
				}
			}

			_, err := fixture.transaction.Exec(t.Context(),
				"INSERT INTO idempotency_keys ("+strings.Join(columns, ",")+") SELECT "+strings.Join(values, ",")+
					" FROM idempotency_keys WHERE actor_id = $1", acceptanceActorID)
			requireJobSQLState(t, err, test.code)
		})
	}
}

func TestProvisionAcceptanceSchemaAuditIsStrictAndAppendOnly(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ name, change, code string }{
		{"wrong UUID version", "id = gen_random_uuid()", "23514"},
		{"unknown operation", "operation_code = 32767", "23514"},
		{"unknown action", "action_code = 4", "23514"},
		{"unknown target", "target_type = 3", "23514"},
		{"empty request", "request_id = ''", "23514"},
		{"large request", "request_id = repeat('x', 65)", "23514"},
		{"control request", "request_id = E'line\\nbreak'", "23514"},
		{"array metadata", "metadata = '[]'::jsonb", "23514"},
		{"scalar metadata", "metadata = '2'::jsonb", "23514"},
		{"missing role", "metadata = '{}'::jsonb", "23514"},
		{"string role", "metadata = '{\"role\":\"2\"}'::jsonb", "23514"},
		{"decimal role", "metadata = '{\"role\":2.0}'::jsonb", "23514"},
		{"unsupported audit role", "metadata = '{\"role\":3}'::jsonb", "23514"},
		{"PII metadata", "metadata = '{\"role\":2,\"email\":\"hidden@example.test\"}'::jsonb", "23514"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := newAcceptanceSchemaFixture(t, true, true)
			fixture.claim(t, fixture.hash[:])
			fixture.finish(t, true, 2)

			columns := []string{"id", "actor_id", "operation_code", "action_code", "target_type", "target_id",
				"command_id", "request_id", "metadata"}
			values := append([]string(nil), columns...)
			values[0] = "uuidv7()"
			column, expression, found := strings.Cut(test.change, " = ")
			require.True(t, found)

			for index, name := range columns {
				if name == column {
					values[index] = expression
				}
			}

			_, err := fixture.transaction.Exec(t.Context(),
				"INSERT INTO audit_events ("+strings.Join(columns, ",")+") SELECT "+strings.Join(values, ",")+
					" FROM audit_events WHERE actor_id = $1", acceptanceActorID)
			requireJobSQLState(t, err, test.code)
		})
	}
}

func TestProvisionAcceptanceSchemaRetainsAcceptedHistory(t *testing.T) {
	t.Parallel()

	for _, statement := range []string{
		"UPDATE idempotency_keys SET request_hash = decode(repeat('00', 32), 'hex')",
		"UPDATE idempotency_keys SET command_id = uuidv7()",
		"UPDATE idempotency_keys SET completed_at = completed_at + interval '1 second'",
		"UPDATE idempotency_keys SET command_state = 1, result_job_id = NULL, completed_at = NULL",
		"DELETE FROM idempotency_keys",
		"TRUNCATE idempotency_keys CASCADE",
		"UPDATE audit_events SET request_id = 'rewritten'",
		"DELETE FROM audit_events",
		"TRUNCATE audit_events",
	} {
		t.Run(statement, func(t *testing.T) {
			t.Parallel()

			fixture := newAcceptanceSchemaFixture(t, true, true)
			fixture.claim(t, fixture.hash[:])
			fixture.finish(t, true, 2)
			_, err := fixture.transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
			require.NoError(t, err)
			_, err = fixture.transaction.Exec(t.Context(), statement)
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestProvisionAcceptanceSchemaRejectsAuditWithoutMatchingCommand(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceSchemaFixture(t, true, true)
	fixture.finish(t, true, 2)
	_, err := fixture.transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	requireJobSQLState(t, err, "23503")
}
