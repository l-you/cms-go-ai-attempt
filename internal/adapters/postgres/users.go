package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errUserRow = errors.New("invalid CMS user mapping")

// UserReader maps local authority only; a successful database lookup is not authentication.
type UserReader struct {
	queries *sqlgen.Queries
}

// NewUserReader accepts an existing pool, connection or transaction at the adapter boundary.
func NewUserReader(database sqlgen.DBTX) *UserReader {
	return &UserReader{queries: sqlgen.New(database)}
}

// Find preserves inactive rows and distinguishes absent mapping from unavailable storage.
func (reader *UserReader) Find(ctx context.Context, identityID identifier.ID) (identity.User, bool, error) {
	if !identityID.Valid() {
		return identity.User{}, false, errUserRow
	}

	row, err := reader.queries.FindUserByIdentity(ctx, pgtype.UUID{Bytes: identityID.Bytes(), Valid: true})
	if errors.Is(err, pgx.ErrNoRows) {
		return identity.User{}, false, nil
	}

	if err != nil {
		return identity.User{}, false, fmt.Errorf("read CMS user: %w", connectionError{cause: err})
	}

	user, err := mapUser(row)
	if err != nil {
		return identity.User{}, false, fmt.Errorf("map CMS user: %w", err)
	}

	return user, true, nil
}

func mapUser(row sqlgen.FindUserByIdentityRow) (identity.User, error) {
	if !row.ID.Valid || !row.OryIdentityID.Valid {
		return identity.User{}, errUserRow
	}

	userID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil {
		return identity.User{}, errUserRow
	}

	externalID, err := identifier.FromBytes(row.OryIdentityID.Bytes)
	if err != nil {
		return identity.User{}, errUserRow
	}

	email, err := identity.ParseEmail(row.Email)
	if err != nil || email.String() != row.Email {
		return identity.User{}, errUserRow
	}

	role, err := identity.ParseRole(row.UserRole)
	if err != nil {
		return identity.User{}, errUserRow
	}

	user, err := identity.NewUser(userID, externalID, email, role, row.Active)
	if err != nil {
		return identity.User{}, errUserRow
	}

	return user, nil
}
