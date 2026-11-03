//go:build integration

package postgres_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type provisionOutcome struct {
	receipt identifier.ID
	err     error
}

func TestProvisionStoreTwentyConcurrentReplaysHaveOneWinner(t *testing.T) {
	t.Parallel()

	const callers = 20

	fixture := newProvisionStoreFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
	scopes := make([]*application.AuthScope, callers)

	for index := range callers {
		scopes[index] = fixture.scope(ctx, t)
		_, err := scopes[index].Require(ctx, identity.ManageUsers)
		require.NoError(t, err)
	}

	start := make(chan struct{})
	results := make(chan provisionOutcome, callers)

	var group sync.WaitGroup

	for index := range callers {
		group.Go(func() {
			<-start

			receipt, err := fixture.service.Provision(ctx, scopes[index], request)
			results <- provisionOutcome{receipt: receipt, err: err}
		})
	}

	close(start)
	group.Wait()
	close(results)

	var accepted identifier.ID

	for result := range results {
		require.NoError(t, result.err)
		require.True(t, result.receipt.IsV7())

		if !accepted.Valid() {
			accepted = result.receipt
		}

		assert.Equal(t, accepted, result.receipt)
	}

	fixture.assertCounts(t, 1)
}

func TestProvisionStoreRevalidatesAuthorityAfterActualLockWait(t *testing.T) {
	t.Parallel()

	for _, change := range []string{"active = false", "user_role = 2"} {
		t.Run(change, func(t *testing.T) {
			t.Parallel()

			fixture := newProvisionStoreFixture(t)

			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			scope := fixture.scope(ctx, t)
			_, err := scope.Require(ctx, identity.ManageUsers)
			require.NoError(t, err)
			writer, err := fixture.database.connection.Begin(ctx)
			require.NoError(t, err)
			t.Cleanup(func() { rollbackProvisionWriter(t, writer) })

			_, err = writer.Exec(ctx, "UPDATE cms_users SET "+change+" WHERE id = $1", acceptanceActorID)
			require.NoError(t, err)

			request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
			result := make(chan provisionOutcome, 1)

			go func() {
				receipt, failure := fixture.service.Provision(ctx, scope, request)
				result <- provisionOutcome{receipt: receipt, err: failure}
			}()

			waitProvisionActorLock(ctx, t, fixture)
			require.NoError(t, writer.Commit(ctx))

			select {
			case outcome := <-result:
				require.ErrorIs(t, outcome.err, application.ErrForbidden)
				assert.False(t, outcome.receipt.Valid())
			case <-ctx.Done():
				require.FailNow(t, "provision did not finish after actor lock release")
			}

			fixture.assertCounts(t, 0)
		})
	}
}

func waitProvisionActorLock(ctx context.Context, t *testing.T, fixture provisionStoreFixture) {
	t.Helper()

	require.Eventually(t, func() bool {
		var waiting bool

		err := fixture.pool.QueryRow(ctx,
			"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() "+
				"AND application_name = 'cms-api' AND wait_event_type = 'Lock' AND query LIKE '%FOR UPDATE%')").
			Scan(&waiting)

		return err == nil && waiting
	}, 2*time.Second, 5*time.Millisecond, "actual actor FOR UPDATE must wait behind the authority writer")
}

func rollbackProvisionWriter(t *testing.T, writer pgx.Tx) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
	defer cancel()

	err := writer.Rollback(ctx)
	if err != nil {
		assert.ErrorIs(t, err, pgx.ErrTxClosed)
	}
}

func TestProvisionStoreCancellationWhileWaitingReleasesTransaction(t *testing.T) {
	t.Parallel()

	fixture := newProvisionStoreFixture(t)

	parent, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()

	ctx, cancel := context.WithCancel(parent)
	defer cancel()

	scope := fixture.scope(ctx, t)
	_, err := scope.Require(ctx, identity.ManageUsers)
	require.NoError(t, err)
	writer, err := fixture.database.connection.Begin(parent)
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, writer) })

	_, err = writer.Exec(parent, "UPDATE cms_users SET active = active WHERE id = $1", acceptanceActorID)
	require.NoError(t, err)

	request := provisionStoreRequest(t, acceptanceCommandID, "new@example.test", identity.Editor)
	result := make(chan provisionOutcome, 1)

	go func() {
		receipt, failure := fixture.service.Provision(ctx, scope, request)
		result <- provisionOutcome{receipt: receipt, err: failure}
	}()

	waitProvisionActorLock(parent, t, fixture)
	cancel()

	select {
	case outcome := <-result:
		require.ErrorIs(t, outcome.err, application.ErrProvisionUnavailable)
		require.ErrorIs(t, outcome.err, context.Canceled)
		assert.False(t, outcome.receipt.Valid())
	case <-parent.Done():
		require.FailNow(t, "cancelled actor lock did not release the operation")
	}

	rollbackProvisionWriter(t, writer)
	fixture.assertCounts(t, 0)

	receipt, err := fixture.service.Provision(parent, fixture.scope(parent, t), request)
	require.NoError(t, err)
	require.True(t, receipt.IsV7())
	fixture.assertCounts(t, 1)
}
