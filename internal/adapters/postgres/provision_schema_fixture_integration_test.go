//go:build integration

package postgres_test

import (
	"crypto/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const acceptanceActorID = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"
const acceptanceCommandID = "880052ae-d32c-4b56-b82d-0dc711080911"

type acceptanceSchemaFixture struct {
	transaction localeTestTransaction
	jobID       string
	hash        [32]byte
}

func newAcceptanceSchemaFixture(t *testing.T, providerMatches, hasActor bool) acceptanceSchemaFixture {
	t.Helper()

	return acceptanceSchemaTransaction(t, localeTransaction(t), providerMatches, hasActor)
}

func acceptanceSchemaTransaction(
	t *testing.T, transaction localeTestTransaction, providerMatches, hasActor bool,
) acceptanceSchemaFixture {
	t.Helper()

	return acceptanceSchemaTransactionForRole(t, transaction, providerMatches, hasActor, identity.Editor)
}

func acceptanceSchemaTransactionForRole(
	t *testing.T, transaction localeTestTransaction, providerMatches, hasActor bool, role identity.Role,
) acceptanceSchemaFixture {
	t.Helper()

	_, err := transaction.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	email := strings.ToLower(rand.Text()) + "@example.test"

	var jobID string

	err = transaction.QueryRow(t.Context(),
		"WITH item AS MATERIALIZED (SELECT uuidv7() AS id) "+
			"INSERT INTO jobs (id, job_kind, semantic_key, payload, created_by) "+
			"SELECT id, 9, $1, jsonb_build_object('commandId', CASE WHEN $2::boolean THEN id ELSE uuidv7() END::text, "+
			"'email', $1::text, 'role', $5::smallint), CASE WHEN $3::boolean THEN $4::uuid ELSE NULL END FROM item "+
			"RETURNING id::text", email, providerMatches, hasActor, acceptanceActorID, int16(role)).Scan(&jobID)
	require.NoError(t, err)
	commandID, err := identifier.Parse(acceptanceCommandID)
	require.NoError(t, err)
	request, err := identity.NewProvisionRequest(commandID, email, role)
	require.NoError(t, err)
	digest, err := request.Fingerprint()
	require.NoError(t, err)

	return acceptanceSchemaFixture{transaction: transaction, jobID: jobID, hash: digest}
}

func (fixture acceptanceSchemaFixture) claim(t *testing.T, digest []byte) {
	t.Helper()

	_, err := fixture.transaction.Exec(t.Context(),
		"INSERT INTO idempotency_keys (actor_id, operation_code, command_id, request_hash) "+
			"VALUES ($1, 1, $2, $3)", acceptanceActorID, acceptanceCommandID, digest)
	require.NoError(t, err)
}

func (fixture acceptanceSchemaFixture) finish(t *testing.T, audit bool, role int16) {
	t.Helper()

	if audit {
		_, err := fixture.transaction.Exec(t.Context(),
			"INSERT INTO audit_events (id, actor_id, operation_code, action_code, target_type, target_id, "+
				"command_id, request_id, metadata) "+
				"VALUES (uuidv7(), $1, 1, 1, 1, $2, $3, 'owned-request', jsonb_build_object('role', $4::smallint))",
			acceptanceActorID, fixture.jobID, acceptanceCommandID, role)
		require.NoError(t, err)
	}

	_, err := fixture.transaction.Exec(t.Context(),
		"UPDATE idempotency_keys SET command_state = 2, result_job_id = $1, completed_at = clock_timestamp() "+
			"WHERE actor_id = $2 AND operation_code = 1 AND command_id = $3",
		fixture.jobID, acceptanceActorID, acceptanceCommandID)
	require.NoError(t, err)
}
