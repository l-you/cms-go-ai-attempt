//go:build integration

package postgres_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExternalLinkURLWaitRespectsTransactionSnapshots(t *testing.T) {
	t.Parallel()

	for _, level := range []pgx.TxIsoLevel{pgx.ReadCommitted, pgx.RepeatableRead, pgx.Serializable} {
		for _, same := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s/duplicate=%t", level, same), func(t *testing.T) {
				t.Parallel()

				runExternalLinkInsertWait(t, level, same)
			})
		}
	}
}

func runExternalLinkInsertWait(t *testing.T, level pgx.TxIsoLevel, same bool) {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	contender := apiRoleConnection(t, database.address)
	observer := apiRoleConnection(t, database.address)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	transactions := beginExternalLinkTransactions(ctx, t, database.connection, contender, level)
	holding, waiting := transactions.holding, transactions.waiting

	var before int

	require.NoError(t, waiting.QueryRow(ctx, "SELECT count(*) FROM public.external_links").Scan(&before))
	require.Zero(t, before)

	first, second := externalLinkSameBucketTargets(t)
	if same {
		second = first
	}

	_, err = insertExternalLinkSchema(ctx, holding, first)
	require.NoError(t, err)

	outcome := make(chan error, 1)

	go func() {
		_, writeError := insertExternalLinkSchema(ctx, waiting, second)
		outcome <- writeError
	}()

	awaitExternalLinkURLLock(ctx, t, observer, contender.PgConn().PID(), database.connection.PgConn().PID())
	require.NoError(t, holding.Commit(ctx))

	select {
	case err = <-outcome:
		finishExternalLinkInsertWait(ctx, t, waiting, contender, level, same, second, err)
	case <-ctx.Done():
		require.FailNow(t, "external link writer did not finish after bucket release")
	}
}

func finishExternalLinkInsertWait(
	ctx context.Context, t *testing.T, waiting pgx.Tx, contender *pgx.Conn,
	level pgx.TxIsoLevel, same bool, target string, writeError error,
) {
	t.Helper()

	if level != pgx.ReadCommitted {
		requireJobSQLState(t, writeError, "40001")
		require.NoError(t, waiting.Rollback(ctx))

		_, writeError = insertExternalLinkSchema(ctx, contender, target)
	} else if writeError == nil {
		require.NoError(t, waiting.Commit(ctx))
	}

	if same {
		requireJobSQLState(t, writeError, "23505")
	} else {
		require.NoError(t, writeError)
	}
}

func awaitExternalLinkURLLock(
	ctx context.Context, t *testing.T, observer *pgx.Conn, waiter, holder uint32,
) {
	t.Helper()

	require.Eventually(t, func() bool {
		var blocked bool

		err := observer.QueryRow(ctx, "SELECT $1::integer = ANY(pg_blocking_pids($2::integer))",
			int64(holder), int64(waiter)).Scan(&blocked)

		return err == nil && blocked
	}, 3*time.Second, 10*time.Millisecond, "URL writer must wait on the actual holder transaction")
}

func externalLinkSameBucketTargets(t *testing.T) (string, string) {
	t.Helper()

	const buckets = 256

	seen := make(map[byte]string, buckets)

	for index := range buckets + 1 {
		candidate := fmt.Sprintf("https://example.com/bucket/%d", index)

		digest := sha256.Sum256([]byte(candidate))
		if prior, found := seen[digest[0]]; found {
			assert.NotEqual(t, prior, candidate)

			return prior, candidate
		}

		seen[digest[0]] = candidate
	}

	require.FailNow(t, "257 targets must share at least one of 256 lock buckets")

	return "", ""
}

func TestExternalLinkURLTwentyConcurrentInsertsHaveOneWinner(t *testing.T) {
	t.Parallel()

	const writers = 20

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	connections := make([]*pgx.Conn, writers)

	for index := range writers {
		connections[index] = apiRoleConnection(t, database.address)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	start := make(chan struct{})
	results := make(chan error, writers)

	var group sync.WaitGroup

	for index := range writers {
		group.Go(func() {
			<-start

			_, insertError := insertExternalLinkSchema(ctx, connections[index], "https://example.com/shared")
			results <- insertError
		})
	}

	close(start)
	group.Wait()
	close(results)

	var accepted int

	for result := range results {
		if result == nil {
			accepted++
		} else {
			requireJobSQLState(t, result, "23505")
		}
	}

	require.Equal(t, 1, accepted)

	var heads, snapshots, changes int

	err = database.connection.QueryRow(ctx, `SELECT
        (SELECT count(*) FROM public.external_links),
        (SELECT count(*) FROM public.external_link_revisions),
        (SELECT count(*) FROM public.metadata_changes WHERE subject_kind = 3)`).
		Scan(&heads, &snapshots, &changes)
	require.NoError(t, err)
	assert.Equal(t, 1, heads)
	assert.Equal(t, 1, snapshots)
	assert.Equal(t, 1, changes)
}

func TestExternalLinkURLConcurrentUpdatesHaveOneWinner(t *testing.T) {
	t.Parallel()

	for _, level := range []pgx.TxIsoLevel{pgx.ReadCommitted, pgx.RepeatableRead, pgx.Serializable} {
		t.Run(string(level), func(t *testing.T) {
			t.Parallel()

			runExternalLinkUpdateWait(t, level)
		})
	}
}

func runExternalLinkUpdateWait(t *testing.T, level pgx.TxIsoLevel) {
	t.Helper()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	first, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/first")
	require.NoError(t, err)
	second, err := insertExternalLinkSchema(t.Context(), database.connection, "https://example.com/second")
	require.NoError(t, err)
	contender := apiRoleConnection(t, database.address)
	observer := apiRoleConnection(t, database.address)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	transactions := beginExternalLinkTransactions(ctx, t, database.connection, contender, level)
	holding, waiting := transactions.holding, transactions.waiting

	var (
		before int
		source pgtype.UUID
	)

	require.NoError(t, waiting.QueryRow(ctx, "SELECT count(*) FROM public.external_links").Scan(&before))
	require.Equal(t, 2, before)

	input := externalLinkSharedInput{
		linkID: first.linkID, source: source, target: "https://example.com/common",
		action: application.MetadataUpdate, retired: false,
	}
	_, err = writeExternalLinkShared(ctx, holding, input)
	require.NoError(t, err)

	input.linkID = second.linkID
	outcome := make(chan error, 1)

	go func() {
		_, writeError := writeExternalLinkShared(ctx, waiting, input)
		outcome <- writeError
	}()

	awaitExternalLinkURLLock(ctx, t, observer, contender.PgConn().PID(), database.connection.PgConn().PID())
	require.NoError(t, holding.Commit(ctx))

	select {
	case err = <-outcome:
		finishExternalLinkUpdateWait(ctx, t, waiting, contender, level, input, err)
	case <-ctx.Done():
		require.FailNow(t, "external link updater did not finish after bucket release")
	}
}

func finishExternalLinkUpdateWait(
	ctx context.Context, t *testing.T, waiting pgx.Tx, contender *pgx.Conn,
	level pgx.TxIsoLevel, input externalLinkSharedInput, writeError error,
) {
	t.Helper()

	if level != pgx.ReadCommitted {
		requireJobSQLState(t, writeError, "40001")
		require.NoError(t, waiting.Rollback(ctx))

		_, writeError = writeExternalLinkShared(ctx, contender, input)
	}

	requireJobSQLState(t, writeError, "23505")

	if level == pgx.ReadCommitted {
		require.NoError(t, waiting.Rollback(ctx))
	}

	var version int64

	err := contender.QueryRow(ctx, "SELECT row_version FROM public.external_links WHERE id = $1",
		input.linkID).Scan(&version)
	require.NoError(t, err)
	assert.EqualValues(t, 1, version, "the losing update must leave the prior head untouched")
}
