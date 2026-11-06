//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestAuthorTranslationSQLRejectsCompetingWriterAfterLock(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationSQL(t)
	competitor := apiRoleConnection(t, database.address)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	transaction, err := database.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	winner := authorTranslationSQLParams(t, initial, 1)
	winner.Name = "Winner"
	_, err = sqlgen.New(transaction).SaveAuthorTranslationRevision(ctx, winner)
	require.NoError(t, err)

	stale := authorTranslationSQLParams(t, initial, 1)
	stale.Name = "Competitor"
	outcome := make(chan error, 1)
	done := make(chan struct{})
	pid := int64(competitor.PgConn().PID())

	go func() {
		defer close(done)

		_, saveErr := sqlgen.New(competitor).SaveAuthorTranslationRevision(ctx, stale)
		outcome <- saveErr
	}()

	defer func() {
		cancel()
		<-done
	}()

	require.Eventually(t, func() bool {
		var blocked bool

		queryErr := transaction.QueryRow(ctx,
			"SELECT cardinality(pg_blocking_pids($1::bigint::integer)) > 0", pid).Scan(&blocked)

		return queryErr == nil && blocked
	}, 2*time.Second, 5*time.Millisecond, "competing locale update must wait on the first writer")

	require.NoError(t, transaction.Commit(ctx))

	select {
	case err = <-outcome:
		require.ErrorIs(t, err, pgx.ErrNoRows)
	case <-ctx.Done():
		require.FailNow(t, "competing locale update did not return")
	}

	var head string

	err = database.connection.QueryRow(ctx,
		"SELECT name FROM public.author_translations WHERE author_id = $1 AND locale = $2",
		initial.AuthorID, initial.Locale).Scan(&head)
	require.NoError(t, err)
	assert.Equal(t, winner.Name, head)
}
