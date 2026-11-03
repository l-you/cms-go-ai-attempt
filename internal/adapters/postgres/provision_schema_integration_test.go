//go:build integration

package postgres_test

import (
	"context"
	"crypto/sha256"

	"time"

	"github.com/RevoTale/cms-go/internal/core/identity"

	"github.com/jackc/pgx/v5"

	"testing"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProvisionAcceptanceSchemaLinksCanonicalJobAuditAndReceipt(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name string
		role identity.Role
	}{
		{"accepted owner", identity.Owner}, {"accepted editor", identity.Editor},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fixture := acceptanceSchemaTransactionForRole(t, localeTransaction(t), true, true, test.role)
			fixture.claim(t, fixture.hash[:])
			fixture.finish(t, true, int16(test.role))
			_, err := fixture.transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
			require.NoError(t, err)

			var exact bool

			err = fixture.transaction.QueryRow(t.Context(),
				"SELECT key.command_state = 2 AND key.result_job_id = job.id AND job.created_by = key.actor_id "+
					"AND job.payload->>'commandId' = job.id::text AND audit.target_id = job.id "+
					"AND audit.created_at BETWEEN key.created_at AND key.completed_at "+
					"FROM idempotency_keys key JOIN jobs job ON job.id = key.result_job_id "+
					"JOIN audit_events audit ON audit.actor_id = key.actor_id AND audit.command_id = key.command_id "+
					"WHERE key.actor_id = $1 AND key.command_id = $2", acceptanceActorID, acceptanceCommandID).Scan(&exact)
			require.NoError(t, err)
			assert.True(t, exact)
		})
	}
}

func TestProvisionAcceptanceSchemaRejectsIncompleteOrMismatchedBundles(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"pending", "missing audit", "wrong fingerprint", "wrong provider ID",
		"system job", "audit role mismatch"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			fixture := newAcceptanceSchemaFixture(t, scenario != "wrong provider ID", scenario != "system job")

			digest := fixture.hash[:]
			if scenario == "wrong fingerprint" {
				digest = make([]byte, 32)
			}

			fixture.claim(t, digest)

			if scenario != "pending" {
				role := int16(2)
				if scenario == "audit role mismatch" {
					role = 1
				}

				fixture.finish(t, scenario != "missing audit", role)
			}

			_, err := fixture.transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
			requireJobSQLState(t, err, "23514")
		})
	}
}

func TestProvisionAcceptanceSchemaCommitsCompleteBundle(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	require.NoError(t, postgres.NewReadiness(database.connection).Ready(t.Context()))
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		rollbackError := transaction.Rollback(ctx)
		if rollbackError != nil {
			assert.ErrorIs(t, rollbackError, pgx.ErrTxClosed)
		}
	})

	fixture := acceptanceSchemaTransaction(t, localeTestTransaction{Tx: transaction}, true, true)
	fixture.claim(t, fixture.hash[:])
	fixture.finish(t, true, 2)
	require.NoError(t, transaction.Commit(t.Context()))
	observer, err := pgx.Connect(t.Context(), database.address)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		assert.NoError(t, observer.Close(ctx))
	})

	var count int

	err = observer.QueryRow(t.Context(),
		"SELECT count(*) FROM idempotency_keys key JOIN audit_events audit "+
			"ON audit.actor_id = key.actor_id AND audit.operation_code = key.operation_code "+
			"AND audit.command_id = key.command_id AND audit.target_id = key.result_job_id "+
			"JOIN jobs job ON job.id = key.result_job_id WHERE key.command_state = 2").Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count, "independent connection must observe one committed complete bundle")
}

func TestProvisionAcceptanceSchemaCommitRollsBackIncompleteBundle(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceSchemaFixture(t, true, true)
	fixture.claim(t, fixture.hash[:])
	err := fixture.transaction.Commit(t.Context())
	requireJobSQLState(t, err, "23514")

	var count int

	err = localeConnection(t).QueryRow(t.Context(), "SELECT count(*) FROM jobs WHERE id = $1", fixture.jobID).Scan(&count)
	require.NoError(t, err)
	assert.Zero(t, count, "failed deferred commit must not retain the tentative job")
}

func TestProvisionAcceptanceSchemaRejectsUnconstructibleMailbox(t *testing.T) {
	t.Parallel()

	const mailbox = "a..b@example.test"

	_, parseError := identity.ParseEmail(mailbox)
	require.Error(t, parseError)

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	var jobID string

	err = transaction.QueryRow(t.Context(),
		"WITH item AS MATERIALIZED (SELECT uuidv7() AS id) "+
			"INSERT INTO jobs (id, job_kind, semantic_key, payload, created_by) "+
			"SELECT id, 9, $1, jsonb_build_object('commandId', id::text, 'email', $1::text, 'role', 2), $2::uuid "+
			"FROM item RETURNING id::text", mailbox, acceptanceActorID).Scan(&jobID)
	require.NoError(t, err)

	body := append([]byte("cms.identity.provision/v1\x00"), byte(2))
	body = append(body, mailbox...)
	fixture := acceptanceSchemaFixture{transaction: transaction, jobID: jobID, hash: sha256.Sum256(body)}
	fixture.claim(t, fixture.hash[:])
	fixture.finish(t, true, 2)
	_, err = transaction.Exec(t.Context(), "SET CONSTRAINTS ALL IMMEDIATE")
	requireJobSQLState(t, err, "23514")
}

func TestProvisionAcceptanceSchemaMailboxMatchesGoWithinStoredBounds(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)

	cases := []string{
		"", "a@b", "a..b@example.test", ".a@example.test", "a.@example.test",
		"a@example..test", "a@.example.test", "a@example.test.", "a(comment)@example.test",
		"\"a\"@example.test", "a@[127.0.0.1]", "a@[127.00.0.1]", "a@[127.1]",
		"a@[256.0.0.1]", "a@[::ffff:127.0.0.1]", "a@[::ffff:127.00.0.1]",
		"a@[::ffff:c000:0280]", "a@[2001:db8::1]", "a@[ipv6:2001:db8::1]",
		"редактор@приклад.test", "é@exemple.test", "😀@example.test", "a\u200bb@example.test",
		"Editor@Example.Test", " editor@example.test ",
	}
	for value := rune(1); value <= 127; value++ {
		cases = append(cases, "a"+string(value)+"b@example.test", "a@ex"+string(value)+"ample.test")
	}

	for _, mailbox := range cases {
		parsed, parseError := identity.ParseEmail(mailbox)

		var actual, storedBounds bool

		err := transaction.QueryRow(t.Context(),
			"SELECT public.valid_provision_mailbox($1::text), "+
				"public.valid_identity_job_payload(9::smallint, "+
				"jsonb_build_object('commandId', $2::text, 'email', $1::text, 'role', 2))",
			mailbox, acceptanceCommandID).Scan(&actual, &storedBounds)
		require.NoError(t, err)

		expected := parseError == nil && parsed.String() == mailbox && storedBounds
		assert.Equalf(t, expected, actual, "canonical mailbox %q", mailbox)
	}
}
