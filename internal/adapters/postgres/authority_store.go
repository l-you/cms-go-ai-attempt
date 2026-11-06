package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errAuthorityStore = errors.New("invalid authority storage configuration or row")

var _ application.AuthorityStore = (*AuthorityStore)(nil)

// AuthorityStore owns guarded local authority transactions on the API pool.
type AuthorityStore struct{ pool *pgxpool.Pool }

// NewAuthorityStore shares the API pool without access to private provider endpoints.
func NewAuthorityStore(pool *pgxpool.Pool) *AuthorityStore {
	return &AuthorityStore{pool: pool}
}

// TransactAuthority holds the database-wide authority guard until commit or rollback.
func (store *AuthorityStore) TransactAuthority(
	ctx context.Context, work func(application.AuthorityTransaction) error,
) error {
	if store == nil || store.pool == nil || ctx == nil || work == nil {
		return errAuthorityStore
	}

	return transactOwnerCommand(ctx, store.pool, func(queries *sqlgen.Queries) error {
		err := queries.LockAuthorityGuard(ctx)
		if err != nil {
			return fmt.Errorf("lock authority guard: %w", connectionError{cause: err})
		}

		return work(&authorityTransaction{queries: queries})
	})
}

type authorityTransaction struct{ queries *sqlgen.Queries }

func (transaction *authorityTransaction) LockUser(
	ctx context.Context, userID identifier.ID,
) (identity.User, bool, error) {
	return lockOwnerCommandUser(ctx, transaction.queries, userID)
}

func (transaction *authorityTransaction) HasOtherActiveOwner(ctx context.Context, target identifier.ID) (bool, error) {
	exists, err := transaction.queries.HasOtherActiveOwner(ctx, pgtype.UUID{Bytes: target.Bytes(), Valid: true})
	if err != nil {
		return false, fmt.Errorf("count other owners: %w", connectionError{cause: err})
	}

	return exists, nil
}

func (transaction *authorityTransaction) FindAuthorityReceipt(
	ctx context.Context, actor identifier.ID, request identity.AuthorityChange,
) (application.AuthorityReceipt, bool, error) {
	fingerprint, err := request.Fingerprint()
	if err != nil || !actor.IsV7() {
		return application.AuthorityReceipt{}, false, errAuthorityStore
	}

	row, err := transaction.queries.ReadAuthorityReceipt(ctx, sqlgen.ReadAuthorityReceiptParams{
		ActorID:       pgtype.UUID{Bytes: actor.Bytes(), Valid: true},
		OperationCode: int16(request.Operation()),
		CommandID:     pgtype.UUID{Bytes: request.CommandID().Bytes(), Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var receipt application.AuthorityReceipt

		return receipt, false, nil
	}

	if err != nil {
		return application.AuthorityReceipt{}, false, fmt.Errorf("read authority receipt: %w", connectionError{cause: err})
	}

	receipt, err := mapAuthorityReceipt(row, fingerprint)

	return receipt, err == nil, err
}

func mapAuthorityReceipt(
	row sqlgen.ReadAuthorityReceiptRow, fingerprint [32]byte,
) (application.AuthorityReceipt, error) {
	if !bytes.Equal(row.RequestHash, fingerprint[:]) {
		return application.AuthorityReceipt{}, application.ErrCommandConflict
	}

	userID, err := identifier.FromBytes(row.ResultUserID.Bytes)
	if err != nil || !row.ResultUserID.Valid || !userID.IsV7() || row.CommandState != 2 {
		return application.AuthorityReceipt{}, errAuthorityStore
	}

	receipt := application.AuthorityReceipt{UserID: userID, JobID: identifier.ID{}}
	if row.ResultJobID.Valid {
		receipt.JobID, err = identifier.FromBytes(row.ResultJobID.Bytes)
		if err != nil || !receipt.JobID.IsV7() {
			return application.AuthorityReceipt{}, errAuthorityStore
		}
	}

	return receipt, nil
}
