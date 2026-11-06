package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

var errLocalTransaction = errors.New("invalid local transaction configuration")

func transactLocalCommand(ctx context.Context, pool *pgxpool.Pool, work func(*sqlgen.Queries) error) (result error) {
	if _, bounded := ctx.Deadline(); !bounded {
		return errLocalTransaction
	}

	transaction, err := pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted, AccessMode: pgx.ReadWrite, DeferrableMode: pgx.NotDeferrable,
		BeginQuery: "", CommitQuery: "",
	})
	if err != nil {
		return fmt.Errorf("begin local command: %w", connectionError{cause: err})
	}

	defer func() { result = rollbackLocalCommand(ctx, transaction, result) }()

	err = work(sqlgen.New(transaction))
	if err != nil {
		return err
	}

	err = ctx.Err()
	if err != nil {
		return fmt.Errorf("cancel local command: %w", connectionError{cause: err})
	}

	err = transaction.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit local command: %w", connectionError{cause: err})
	}

	return nil
}

func rollbackLocalCommand(ctx context.Context, transaction pgx.Tx, result error) error {
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second)
	defer cancel()

	err := transaction.Rollback(cleanup)
	if err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		return errors.Join(result, connectionError{cause: err})
	}

	return result
}
