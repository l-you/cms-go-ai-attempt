package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// AuthorCreationReceipt identifies the stable initial heads returned for identical retries.
type AuthorCreationReceipt struct {
	AuthorID         identifier.ID
	GlobalRevisionID identifier.ID
	LocaleRevisionID identifier.ID
}

func (receipt AuthorCreationReceipt) matches(_ content.AuthorCreation) bool {
	return receipt.AuthorID.IsV7() && receipt.GlobalRevisionID.IsV7() && receipt.LocaleRevisionID.IsV7()
}

// AuthorCreationTransaction holds the actor lock and all local effects until commit.
type AuthorCreationTransaction interface {
	LockActor(ctx context.Context, actor identifier.ID) (identity.User, bool, error)
	FindAuthorCreation(
		ctx context.Context, actor, commandID identifier.ID,
	) (AuthorCreationReceipt, [32]byte, bool, error)
	// AcceptAuthorCreation persists the new heads, snapshots, receipt, audit and search projection together.
	AcceptAuthorCreation(
		ctx context.Context, actor identifier.ID, audit AuditContext, request content.AuthorCreation, fingerprint [32]byte,
	) (AuthorCreationReceipt, error)
}

// AuthorCreationStore owns the transaction and reports a commit failure without claiming acceptance.
type AuthorCreationStore interface {
	TransactAuthorCreation(ctx context.Context, work func(AuthorCreationTransaction) error) error
}

var (
	// ErrInvalidAuthorCreation identifies an invalid normalized author creation.
	ErrInvalidAuthorCreation = errors.New("invalid author creation")
	// ErrAuthorSlugTaken indicates a canonical slug already owned by another author.
	ErrAuthorSlugTaken = errors.New("author slug already exists")
	// ErrAuthorReferenceUnavailable indicates a missing linked user or missing/deleted avatar.
	ErrAuthorReferenceUnavailable = errors.New("author reference unavailable")
	// ErrAuthorCreationUnavailable redacts infrastructure and commit diagnostics.
	ErrAuthorCreationUnavailable = errors.New("author creation unavailable")
	errAuthorCreationStore       = errors.New("invalid author creation configuration or receipt")
)

// AuthorCreationService authorizes new editorial profiles and stable receipt replay.
type AuthorCreationService struct{ store AuthorCreationStore }

// NewAuthorCreationService requires a transaction-owning storage port.
func NewAuthorCreationService(store AuthorCreationStore) (*AuthorCreationService, error) {
	if store == nil {
		return nil, errAuthorCreationStore
	}

	return &AuthorCreationService{store: store}, nil
}

// Create requires editorial capability and rechecks active local authority inside the transaction.
func (service *AuthorCreationService) Create(
	ctx context.Context, authorization Authorization, request content.AuthorCreation,
) (AuthorCreationReceipt, error) {
	if service == nil || service.store == nil {
		return AuthorCreationReceipt{}, authorCreationFailure(errAuthorCreationStore)
	}

	flow := editorialCommandFlow[content.AuthorCreation, AuthorCreationReceipt, AuthorCreationTransaction]{
		transact: service.store.TransactAuthorCreation,
		find:     AuthorCreationTransaction.FindAuthorCreation,
		accept:   AuthorCreationTransaction.AcceptAuthorCreation,
	}

	var receipt AuthorCreationReceipt

	err := flow.apply(ctx, authorization, request, ErrInvalidAuthorCreation, &receipt)
	if err != nil {
		return AuthorCreationReceipt{}, authorCreationFailure(err)
	}

	return receipt, nil
}

func authorCreationFailure(cause error) error {
	return localCommandFailure(cause, ErrAuthorCreationUnavailable, ErrForbidden, ErrUnauthenticated,
		ErrCommandConflict, ErrInvalidAuthorCreation, ErrAuthorSlugTaken, ErrAuthorReferenceUnavailable)
}
