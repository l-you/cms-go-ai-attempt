//go:build integration

package postgres_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorityAcceptanceSchema(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		operation identity.AuthorityOperation
		scenario  authoritySchemaCase
	}{
		{"committed disable", identity.DisableUser, authorityComplete},
		{"committed role change", identity.ChangeUserRole, authorityComplete},
		{"disable without effect", identity.DisableUser, authorityMissingEffect},
		{"role without effect", identity.ChangeUserRole, authorityMissingEffect},
		{"mismatched authority fingerprint", identity.DisableUser, authorityWrongHash},
		{"last owner", identity.DisableUser, authorityLastOwner},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			database := newAcceptanceDatabaseFixture(t)

			err := writeAuthoritySchemaBundle(t, database, test.operation, test.scenario)
			if test.scenario != authorityComplete {
				requireJobSQLState(t, err, "23514")
				assertAuthorityLedgerCount(t, database, 0)

				return
			}

			require.NoError(t, err)
			assertAuthorityLedgerCount(t, database, 1)
		})
	}
}

type authoritySchemaCase uint8

const (
	authorityComplete authoritySchemaCase = iota + 1
	authorityMissingEffect
	authorityWrongHash
	authorityLastOwner
)

const authorityActorID = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"
const authorityTargetID = "017f22e2-79b0-7cc3-98c4-dc0c0c073990"

func writeAuthoritySchemaBundle(
	t *testing.T, database acceptanceDatabaseFixture, operation identity.AuthorityOperation, scenario authoritySchemaCase,
) error {
	t.Helper()

	ctx := t.Context()
	_, err := database.connection.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)
	_, err = database.connection.Exec(ctx, "UPDATE cms_users SET user_role = 1")
	require.NoError(t, err)
	_, err = database.connection.Exec(ctx, "INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) "+
		"VALUES ($1, gen_random_uuid(), 'subject@example.test', 2, true)", authorityTargetID)
	require.NoError(t, err)

	target := authorityTargetID
	if scenario == authorityLastOwner {
		target = authorityActorID
	}

	hash := authoritySchemaFingerprint(t, operation, target)
	if scenario == authorityWrongHash {
		hash[0] ^= 1
	}

	transaction, err := database.connection.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	_, err = transaction.Exec(ctx, "INSERT INTO idempotency_keys(actor_id,operation_code,command_id,request_hash) "+
		"VALUES ($1,$2,$3,$4)", authorityActorID, int16(operation), acceptanceCommandID, hash[:])
	require.NoError(t, err)

	var job pgtype.UUID

	targetType, metadata := int16(2), `{"role":1}`
	if operation == identity.DisableUser {
		targetType, metadata = 1, "{}"
		err = transaction.QueryRow(ctx, "INSERT INTO jobs(id,job_kind,semantic_key,payload,created_by) "+
			"SELECT uuidv7(),10,ory_identity_id::text,jsonb_build_object('identityId',ory_identity_id::text),$2 "+
			"FROM cms_users WHERE id=$1 RETURNING id", target, authorityActorID).Scan(&job)
		require.NoError(t, err)
	}

	if scenario != authorityMissingEffect {
		_, err = transaction.Exec(ctx, "UPDATE cms_users SET active=$2,"+
			"user_role=CASE WHEN $2 THEN $3::smallint ELSE user_role END WHERE id=$1",
			target, operation == identity.ChangeUserRole, int16(identity.Owner))
		require.NoError(t, err)
	}

	_, err = transaction.Exec(ctx, "INSERT INTO audit_events(id,actor_id,operation_code,action_code,"+
		"target_type,target_id,"+
		"target_user_id,command_id,request_id,metadata) VALUES(uuidv7(),$1,$2,$2,$3,$4,$5,$6,'authority-schema',$7::jsonb)",
		authorityActorID, int16(operation), targetType, job, target, acceptanceCommandID, metadata)
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, "UPDATE idempotency_keys SET command_state=2,result_job_id=$1,result_user_id=$2,"+
		"completed_at=clock_timestamp() WHERE actor_id=$3 AND operation_code=$4 AND command_id=$5",
		job, target, authorityActorID, int16(operation), acceptanceCommandID)
	require.NoError(t, err)

	err = transaction.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit authority bundle: %w", err)
	}

	return nil
}

func authoritySchemaFingerprint(t *testing.T, operation identity.AuthorityOperation, target string) [32]byte {
	t.Helper()

	command, err := identifier.Parse(acceptanceCommandID)
	require.NoError(t, err)
	user, err := identifier.Parse(target)
	require.NoError(t, err)
	request, err := identity.NewDisableUserRequest(command, user)
	require.NoError(t, err)

	if operation == identity.ChangeUserRole {
		request, err = identity.NewChangeUserRoleRequest(command, user, identity.Owner)
		require.NoError(t, err)
	}

	hash, err := request.Fingerprint()
	require.NoError(t, err)

	return hash
}

func assertAuthorityLedgerCount(t *testing.T, database acceptanceDatabaseFixture, expected int) {
	t.Helper()

	var receipts, audits int

	err := database.connection.QueryRow(t.Context(),
		"SELECT (SELECT count(*) FROM idempotency_keys),(SELECT count(*) FROM audit_events)").Scan(&receipts, &audits)
	require.NoError(t, err)
	assert.Equal(t, expected, receipts)
	assert.Equal(t, expected, audits)
}
