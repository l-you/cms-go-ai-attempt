package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WorkerConnection owns one exclusive connection until Release.
type WorkerConnection struct{ session *pgxpool.Conn }

// AcquireWorkerConnection reserves a connection for one worker port.
func AcquireWorkerConnection(ctx context.Context, pool *pgxpool.Pool) (*WorkerConnection, error) {
	session, err := pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("acquire worker connection: %w", connectionError{cause: err})
	}

	return &WorkerConnection{session: session}, nil
}

// Conn provides the idle connection to PostgreSQL adapters.
func (connection *WorkerConnection) Conn() *pgx.Conn { return connection.session.Conn() }

// Release returns the connection after supervised work has joined.
func (connection *WorkerConnection) Release() { connection.session.Release() }
