//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errProvisionCallback = errors.New("owned callback failure")

func TestProvisionStoreCommitsAndReplays(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		t.Run(map[identity.Role]string{identity.Owner: "owner", identity.Editor: "editor"}[role], func(t *testing.T) {
			t.Parallel()

			fixture := newProvisionStoreFixture(t)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			request := provisionStoreRequest(t, acceptanceCommandID, "New@Example.Test", role)
			first, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
			require.NoError(t, err)
			require.True(t, first.IsV7())
			assert.NotEqual(t, request.CommandID(), first)
			request = provisionStoreRequest(t, acceptanceCommandID, " new@example.test ", role)
			repeated, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
			require.NoError(t, err)
			assert.Equal(t, first, repeated)
			fixture.assertCounts(t, 1)

			var exact bool

			err = fixture.database.connection.QueryRow(ctx,
				"SELECT key.command_state = 2 AND key.request_hash = $2 AND job.job_state = 1 "+
					"AND job.job_kind = 9 AND job.created_by = key.actor_id "+
					"AND job.payload->>'commandId' = job.id::text AND job.payload->>'email' = 'new@example.test' "+
					"AND (job.payload->>'role')::smallint = $3 AND audit.metadata = jsonb_build_object('role', $3::smallint) "+
					"AND audit.request_id = 'owned-provision-request' AND audit.target_id = job.id "+
					"FROM idempotency_keys key JOIN jobs job ON job.id = key.result_job_id "+
					"JOIN audit_events audit ON audit.actor_id = key.actor_id AND audit.command_id = key.command_id "+
					"WHERE job.id = $1", first.String(), mustProvisionFingerprint(t, request), int16(role)).Scan(&exact)
			require.NoError(t, err)
			assert.True(t, exact, "independent connection must see the complete canonical accepted bundle")
		})
	}
}

func mustProvisionFingerprint(t *testing.T, request identity.ProvisionRequest) []byte {
	t.Helper()

	fingerprint, err := request.Fingerprint()
	require.NoError(t, err)

	return fingerprint[:]
}

func TestProvisionStoreConflictsLeaveNoPartialHistory(t *testing.T) {
	t.Parallel()

	fixture := newProvisionStoreFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
	first, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
	require.NoError(t, err)

	for _, conflict := range []identity.ProvisionRequest{
		provisionStoreRequest(t, acceptanceCommandID, "different@example.test", identity.Editor),
		provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Owner),
		provisionStoreRequest(t, "880052ae-d32c-4b56-b82d-0dc711080912", "new@example.test", identity.Editor),
	} {
		receipt, failure := fixture.service.Provision(ctx, fixture.scope(ctx, t), conflict)
		require.ErrorIs(t, failure, application.ErrCommandConflict)
		assert.False(t, receipt.Valid())
		assert.NotContains(t, fmt.Sprintf("%v / %+v / %#v", failure, failure, failure), "new@example.test")
		fixture.assertCounts(t, 1)
	}

	repeated, err := fixture.service.Provision(ctx, fixture.scope(ctx, t), request)
	require.NoError(t, err)
	assert.Equal(t, first, repeated)
}

func TestProvisionStoreRollbackAndCancellationRemoveTentativeBundle(t *testing.T) {
	t.Parallel()

	for _, cancelled := range []bool{false, true} {
		t.Run(map[bool]string{false: "callback failure", true: "cancel after writes"}[cancelled], func(t *testing.T) {
			t.Parallel()

			fixture := newProvisionStoreFixture(t)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
			actor, err := identifier.Parse(acceptanceActorID)
			require.NoError(t, err)

			expected := errProvisionCallback

			if cancelled {
				expected = context.Canceled
			}

			err = fixture.store.TransactProvision(ctx, func(transaction application.ProvisionTransaction) error {
				user, found, lockError := transaction.LockActor(ctx, actor)
				require.NoError(t, lockError)
				require.True(t, found)
				require.Equal(t, identity.Owner, user.Role())

				receipt, acceptError := transaction.AcceptProvision(ctx, actor,
					application.AuditContext{RequestID: "owned-rollback"}, request)
				require.NoError(t, acceptError)
				require.True(t, receipt.IsV7())

				if cancelled {
					cancel()

					return nil
				}

				return expected
			})
			require.ErrorIs(t, err, expected)
			fixture.assertCounts(t, 0)
		})
	}
}
