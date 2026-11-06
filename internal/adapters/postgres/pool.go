package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errAPIPoolQueryMode = errors.New("API queries require PostgreSQL parameter descriptions")

type connectionError struct {
	cause error
}

func (connectionError) Error() string { return "database connection unavailable or misconfigured" }

func (failure connectionError) GoString() string { return failure.Error() }

func (failure connectionError) Unwrap() error { return failure.cause }

// Open constructs and verifies the bounded API pool; URL pool hints cannot override API limits.
func Open(ctx context.Context, databaseURL string, maximumConnections int32) (*pgxpool.Pool, error) {
	const (
		maximumAllowedPool = 20
		cacheCapacity      = 32
		connectTimeout     = 3 * time.Second
	)

	if databaseURL == "" || maximumConnections <= 0 || maximumConnections > maximumAllowedPool {
		return nil, connectionError{cause: nil}
	}

	configuration, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, connectionError{cause: err}
	}

	mode := configuration.ConnConfig.DefaultQueryExecMode
	if mode == pgx.QueryExecModeExec || mode == pgx.QueryExecModeSimpleProtocol {
		return nil, connectionError{cause: errAPIPoolQueryMode}
	}

	configuration.MaxConns = maximumConnections
	configuration.MinConns = 0
	configuration.MinIdleConns = 0
	configuration.PingTimeout = time.Second
	configuration.ConnConfig.ConnectTimeout = connectTimeout
	configuration.ConnConfig.StatementCacheCapacity = cacheCapacity
	configuration.ConnConfig.DescriptionCacheCapacity = cacheCapacity
	configuration.ConnConfig.RuntimeParams["application_name"] = "cms-api"
	configuration.ConnConfig.RuntimeParams["timezone"] = "UTC"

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
