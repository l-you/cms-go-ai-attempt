package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgconn/ctxwatch"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OpenWorker verifies a separate bounded pool with protocol cancellation for private job I/O.
func OpenWorker(ctx context.Context, databaseURL string, maximumConnections int32) (*pgxpool.Pool, error) {
	const (
		minimumWorkerConnections = 2
		maximumWorkerConnections = 20
		workerCacheCapacity      = 32
		workerConnectTimeout     = 3 * time.Second
	)

	if databaseURL == "" || maximumConnections < minimumWorkerConnections ||
		maximumConnections > maximumWorkerConnections {
		return nil, connectionError{cause: nil}
	}

	configuration, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, connectionError{cause: err}
	}

	configuration.MaxConns, configuration.MinConns, configuration.MinIdleConns = maximumConnections, 0, 0
	configuration.PingTimeout = time.Second
	configuration.ConnConfig.ConnectTimeout = workerConnectTimeout
	configuration.ConnConfig.StatementCacheCapacity = workerCacheCapacity
	configuration.ConnConfig.DescriptionCacheCapacity = workerCacheCapacity
	configuration.ConnConfig.RuntimeParams["application_name"] = "cms-worker"
	configuration.ConnConfig.RuntimeParams["timezone"] = "UTC"
	configuration.ConnConfig.RuntimeParams["statement_timeout"] = "5000"
	configuration.ConnConfig.BuildContextWatcherHandler = func(connection *pgconn.PgConn) ctxwatch.Handler {
		return &pgconn.CancelRequestContextWatcherHandler{
			Conn: connection, CancelRequestDelay: 0, DeadlineDelay: time.Second,
		}
	}

	pool, err := pgxpool.NewWithConfig(ctx, configuration)
	if err != nil {
		return nil, connectionError{cause: err}
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()

		return nil, connectionError{cause: err}
	}

	return pool, nil
}
