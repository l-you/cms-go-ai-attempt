//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestExternalLinkStoreConcurrentReplayWaitsForActor(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := externalLinkStoreFixture(ctx, t, fixture)
	observer := apiRoleConnection(t, fixture.database.address)
	request := externalLinkStoreRequest(t, sharedFixtureCommandID(t), externalLinkSQLTarget, externalLinkSQLTitle)
	holding, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, holding)

	_, err = holding.Exec(ctx, "SELECT id FROM public.cms_users WHERE id = $1 FOR UPDATE", acceptanceActorID)
	require.NoError(t, err)

	type outcome struct {
		receipt application.ExternalLinkCreationReceipt
		err     error
	}

	results := make(chan outcome, 2)

	for range 2 {
		go func() {
			receipt, createErr := service.Create(ctx, scope, request)
			results <- outcome{receipt: receipt, err: createErr}
		}()
	}

	waitExternalLinkActorLock(ctx, t, observer, fixture.role, fixture.database.connection.PgConn().PID())
	require.NoError(t, holding.Commit(ctx))

	var first application.ExternalLinkCreationReceipt

	for index := range 2 {
		select {
		case result := <-results:
			require.NoError(t, result.err)

			if index == 0 {
				first = result.receipt
				assert.True(t, first.ExternalLinkID.IsV7())
			}

			assert.Equal(t, first, result.receipt)
		case <-ctx.Done():
			require.FailNow(t, "link creation did not finish after the actor lock was released")
		}
	}

	requireExternalLinkAcceptanceRows(t, fixture.database, 7)
}

func waitExternalLinkActorLock(ctx context.Context, t *testing.T, observer *pgx.Conn, role string, blocker uint32) {
	t.Helper()

	wait, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	poll := time.NewTicker(10 * time.Millisecond)
	defer poll.Stop()

	for {
		var blocked bool

		err := observer.QueryRow(wait, `SELECT count(*) = 2
            AND coalesce(bool_or($2::bigint::integer = ANY(pg_blocking_pids(pid))), false)
        FROM pg_catalog.pg_stat_activity
        WHERE usename = $1 AND query LIKE '%LockProvisionActor%' AND wait_event_type = 'Lock'`,
			role, int64(blocker)).Scan(&blocked)
		require.NoError(t, err)

		if blocked {
			return
		}

		select {
		case <-wait.Done():
			require.FailNow(t, "both restricted link creators did not reach the actor lock")
		case <-poll.C:
		}
	}
}

func TestExternalLinkStoreDeferredCommitFailureRollsBackBundle(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := externalLinkStoreFixture(ctx, t, fixture)
	_, err := fixture.database.connection.Exec(ctx, `CREATE FUNCTION public.reject_link_receipt() RETURNS trigger
        LANGUAGE plpgsql AS $$ BEGIN
            RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned link commit failure'; END $$;
        CREATE CONSTRAINT TRIGGER reject_link_receipt AFTER INSERT OR UPDATE ON public.idempotency_keys
        DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN (NEW.operation_code = 9)
        EXECUTE FUNCTION public.reject_link_receipt()`)
	require.NoError(t, err)

	request := externalLinkStoreRequest(t, sharedFixtureCommandID(t), externalLinkSQLTarget, externalLinkSQLTitle)
	receipt, err := service.Create(ctx, scope, request)
	require.ErrorIs(t, err, application.ErrExternalLinkCreationUnavailable)
	requireJobSQLState(t, err, "23514")
	assert.Equal(t, application.ErrExternalLinkCreationUnavailable.Error(), err.Error())
	assert.Zero(t, receipt)
	requireExternalLinkAcceptanceRows(t, fixture.database, 0)

	_, err = fixture.database.connection.Exec(ctx,
		"DROP TRIGGER reject_link_receipt ON public.idempotency_keys")
	require.NoError(t, err)
	receipt, err = service.Create(ctx, scope, request)
	require.NoError(t, err)
	assert.True(t, receipt.ExternalLinkID.IsV7())
	requireExternalLinkAcceptanceRows(t, fixture.database, 7)
}
