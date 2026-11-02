//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
)

func TestPublicLocalesGraphQLCancellation(t *testing.T) {
	t.Parallel()

	transaction := localeTransaction(t)
	_, err := transaction.Exec(t.Context(), "LOCK TABLE locales IN ACCESS EXCLUSIVE MODE")
	require.NoError(t, err)

	observer := localeConnection(t)
	trace := cancellationTrace{started: make(chan struct{}), finished: make(chan error, 1)}
	connection := localeConnection(t, trace)
	service := application.NewLocales(postgres.NewLocaleReader(connection))
	server := httptest.NewServer(localeGraphQLHandler(t, service))
	closeCancellationServer(t, server, transaction)

	const deadline = 5 * time.Second

	bounded, stop := context.WithTimeout(t.Context(), deadline)
	defer stop()

	requestContext, cancel := context.WithCancel(bounded)
	defer cancel()

	request, err := http.NewRequestWithContext(requestContext, http.MethodPost, server.URL,
		strings.NewReader(`{"query":"{ publicLocales { code } }"}`))
	require.NoError(t, err)
	request.Header.Set("Content-Type", "application/json")

	completed := make(chan error, 1)
	go requestResult(server.Client(), request, completed)

	select {
	case <-trace.started:
	case <-bounded.Done():
		t.Fatal("GraphQL did not reach the real SQL query")
	}

	// TraceQueryStart precedes pgx I/O; observe an actual backend lock before cancellation.
	waiting := func() bool {
		var blocked bool

		queryErr := observer.QueryRow(bounded,
			"SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE pid::bigint = $1 "+
				"AND state = 'active' AND wait_event_type = 'Lock')", int64(connection.PgConn().PID())).Scan(&blocked)
		require.NoError(t, queryErr)

		return blocked
	}
	require.Eventually(t, waiting, time.Second, 5*time.Millisecond,
		"PostgreSQL must be waiting on the held table lock before cancellation")
	cancel()
	require.ErrorIs(t, <-completed, context.Canceled)

	select {
	case err := <-trace.finished:
		require.ErrorIs(t, err, context.Canceled)
	case <-bounded.Done():
		t.Fatal("client cancellation did not release the blocked PostgreSQL query")
	}

	require.Eventually(t, func() bool { return !waiting() }, time.Second, 5*time.Millisecond,
		"cancellation must release the backend wait before the fixture rolls back its lock")
}

type cancellationTrace struct {
	started  chan struct{}
	finished chan error
}

func (trace cancellationTrace) TraceQueryStart(
	ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData,
) context.Context {
	close(trace.started)

	return ctx
}

func (trace cancellationTrace) TraceQueryEnd(_ context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	trace.finished <- data.Err
}

func requestResult(client *http.Client, request *http.Request, completed chan<- error) {
	response, err := client.Do(request)
	if response != nil {
		err = errors.Join(err, response.Body.Close())
	}

	completed <- err
}

func closeCancellationServer(t *testing.T, server *httptest.Server, transaction localeTestTransaction) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		err := transaction.Rollback(ctx)
		if !errors.Is(err, pgx.ErrTxClosed) {
			require.NoError(t, err)
		}

		server.Close()
	})
}
