//go:build integration

package postgres_test

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestExternalLinkURLReleasedTargetUsesFreshSnapshot(t *testing.T) {
	t.Parallel()

	for _, level := range []pgx.TxIsoLevel{pgx.ReadCommitted, pgx.RepeatableRead, pgx.Serializable} {
		t.Run(string(level), func(t *testing.T) {
			t.Parallel()

			runExternalLinkReleasedTarget(t, level)
		})
	}
}

func runExternalLinkReleasedTarget(t *testing.T, level pgx.TxIsoLevel) {
	t.Helper()

	const (
		oldURL = "https://example.com/release-old"
		newURL = "https://example.com/release-new"
	)

	oldDigest := sha256.Sum256([]byte(oldURL))
	newDigest := sha256.Sum256([]byte(newURL))
	require.NotEqual(t, oldDigest[0], newDigest[0], "the test must wait on the released old bucket")

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	link, err := insertExternalLinkSchema(t.Context(), database.connection, oldURL)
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
	require.Equal(t, 1, before)

	_, err = writeExternalLinkShared(ctx, holding, externalLinkSharedInput{
		linkID: link.linkID, source: source, target: newURL, action: application.MetadataUpdate, retired: false,
	})
	require.NoError(t, err)

	outcome := make(chan error, 1)

	go func() {
		_, insertError := insertExternalLinkSchema(ctx, waiting, oldURL)
		outcome <- insertError
	}()

	awaitExternalLinkURLLock(ctx, t, observer, contender.PgConn().PID(), database.connection.PgConn().PID())
	require.NoError(t, holding.Commit(ctx))

	select {
	case err = <-outcome:
		finishExternalLinkInsertWait(ctx, t, waiting, contender, level, false, oldURL, err)
	case <-ctx.Done():
		require.FailNow(t, "released target writer did not finish after old bucket release")
	}
}
