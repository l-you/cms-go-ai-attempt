package application

import (
	"context"
	"errors"
	"fmt"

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

func (receipt AuthorCreationReceipt) valid() bool {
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

	principal, fingerprint, err := prepareAuthorCommand(ctx, authorization, request.Fingerprint, ErrInvalidAuthorCreation)
	if err != nil {
		return AuthorCreationReceipt{}, authorCreationFailure(err)
	}

	var receipt AuthorCreationReceipt

	err = service.store.TransactAuthorCreation(ctx, func(transaction AuthorCreationTransaction) error {
		var creationError error

		receipt, creationError = acceptAuthorCreation(ctx, transaction, principal, request, fingerprint)

		return creationError
	})
	if err != nil {
		return AuthorCreationReceipt{}, authorCreationFailure(err)
	}

	if !receipt.valid() {
		return AuthorCreationReceipt{}, authorCreationFailure(errAuthorCreationStore)
	}

	return receipt, nil
}

func acceptAuthorCreation(
	ctx context.Context, transaction AuthorCreationTransaction, principal Principal,
	request content.AuthorCreation, fingerprint [32]byte,
) (AuthorCreationReceipt, error) {
	actor, err := lockAuthorCommandActor(ctx, transaction, principal.ID())
	if err != nil {
		return AuthorCreationReceipt{}, err
	}

	receipt, acceptedHash, replay, err := transaction.FindAuthorCreation(ctx, actor, request.CommandID())
	if err != nil {
		return AuthorCreationReceipt{}, fmt.Errorf("read author creation receipt: %w", err)
	}

	if replay {
		if acceptedHash != fingerprint {
			return AuthorCreationReceipt{}, ErrCommandConflict
		}
	} else {
		receipt, err = transaction.AcceptAuthorCreation(ctx, actor,
			AuditContext{RequestID: principal.RequestID()}, request, fingerprint)
		if err != nil {
			return AuthorCreationReceipt{}, fmt.Errorf("accept author creation: %w", err)
		}
	}

	err = localCommandContext(ctx)
	if err != nil {
		return AuthorCreationReceipt{}, err
	}

	if !receipt.valid() {
		return AuthorCreationReceipt{}, errAuthorCreationStore
	}

	return receipt, nil
}

type authorCommandActorLocker interface {
	LockActor(ctx context.Context, actor identifier.ID) (identity.User, bool, error)
}

var errAuthorCommandConfiguration = errors.New("invalid author command authorization or actor locker")

func lockAuthorCommandActor(
	ctx context.Context, locker authorCommandActorLocker, expected identifier.ID,
) (identifier.ID, error) {
	if locker == nil {
		return identifier.ID{}, errAuthorCommandConfiguration
	}

	err := localCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, err
	}

	actor, found, err := locker.LockActor(ctx, expected)
	if err != nil {
		return identifier.ID{}, fmt.Errorf("lock editorial command actor: %w", err)
	}

	err = localCommandContext(ctx)
	if err != nil {
		return identifier.ID{}, err
	}

	if !found || actor.ID() != expected || !actor.Active() || !actor.Role().Allows(identity.EditContent) {
		return identifier.ID{}, ErrForbidden
	}

	return actor.ID(), nil
}

func prepareAuthorCommand(
	ctx context.Context, authorization Authorization, fingerprint func() ([32]byte, error), invalid error,
) (Principal, [32]byte, error) {
	err := localCommandContext(ctx)
	if err != nil {
		return Principal{}, [32]byte{}, err
	}

	digest, err := fingerprint()
	if err != nil {
		return Principal{}, [32]byte{}, invalid
	}

	principal, err := authorCommandPrincipal(ctx, authorization)

	return principal, digest, err
}

func authorCommandPrincipal(ctx context.Context, authorization Authorization) (Principal, error) {
	if authorization == nil {
		return Principal{}, errAuthorCommandConfiguration
	}

	principal, err := authorization.Require(ctx, identity.EditContent)
	if err != nil {
		return Principal{}, fmt.Errorf("authorize editorial command: %w", err)
	}

	if !principal.Role().Allows(identity.EditContent) {
		return Principal{}, ErrForbidden
	}

	if !principal.ID().IsV7() || principal.RequestID() == "" || len(principal.RequestID()) > maximumAuditRequestIDBytes {
		return Principal{}, errAuthorCommandConfiguration
	}

	return principal, nil
}

func authorCreationFailure(cause error) error {
	return localCommandFailure(cause, ErrAuthorCreationUnavailable, ErrForbidden, ErrUnauthenticated,
		ErrCommandConflict, ErrInvalidAuthorCreation, ErrAuthorSlugTaken, ErrAuthorReferenceUnavailable)
}
