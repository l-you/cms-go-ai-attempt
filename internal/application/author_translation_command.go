package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var (
	// ErrInvalidAuthorTranslation identifies an unconstructed translation command.
	ErrInvalidAuthorTranslation = errors.New("invalid author translation command")
	// ErrAuthorTranslationNotFound identifies an absent editable scope.
	ErrAuthorTranslationNotFound = errors.New("author translation not found")
	// ErrAuthorTranslationSource identifies a missing or wrong-scope restore source.
	ErrAuthorTranslationSource = errors.New("author translation restore source not found")
	// ErrAuthorTranslationStale identifies an optimistic precondition conflict.
	ErrAuthorTranslationStale = errors.New("author translation head changed")
	// ErrAuthorTranslationUnavailable redacts failed persistence and commit diagnostics.
	ErrAuthorTranslationUnavailable = errors.New("author translation command unavailable")
	errAuthorTranslationStore       = errors.New("invalid author translation store or receipt")
)

// AuthorTranslationStaleError carries only safe metadata about the locked current head.
type AuthorTranslationStaleError struct{ Current AuthorHead }

func (failure AuthorTranslationStaleError) Error() string { return ErrAuthorTranslationStale.Error() }
func (failure AuthorTranslationStaleError) Unwrap() error { return ErrAuthorTranslationStale }

// AuthorTranslationReceipt identifies the accepted scope and its resulting immutable snapshot.
type AuthorTranslationReceipt struct {
	AuthorID identifier.ID
	Locale   locale.Code
	Head     AuthorHead
}

func (receipt AuthorTranslationReceipt) matches(command content.AuthorTranslationCommand) bool {
	target := command.Target()

	if receipt.AuthorID != target.AuthorID || receipt.Locale != target.Locale || !receipt.Head.RevisionID.IsV7() {
		return false
	}

	if receipt.Head.RevisionID == target.ExpectedRevisionID {
		return command.Action() == content.AuthorTranslationEdit && receipt.Head.Version == target.ExpectedVersion
	}

	return receipt.Head.RevisionID != command.SourceRevisionID() &&
		receipt.Head.Version > 0 && receipt.Head.Version-1 == target.ExpectedVersion
}

// AuthorTranslationTransaction holds the actor and author locks through commit.
type AuthorTranslationTransaction interface {
	LockActor(ctx context.Context, actor identifier.ID) (identity.User, bool, error)
	FindAuthorTranslationReceipt(
		ctx context.Context, actor, commandID identifier.ID,
	) (AuthorTranslationReceipt, [32]byte, bool, error)
	// LockAuthorTranslation locks the live author before checking its exact locale. An absent author is an error.
	LockAuthorTranslation(ctx context.Context, authorID identifier.ID, code locale.Code) (AuthorHead, bool, error)
	// AcceptAuthorTranslation records the receipt and atomically writes snapshot, audit and search when changed.
	AcceptAuthorTranslation(
		ctx context.Context, actor identifier.ID, audit AuditContext,
		command content.AuthorTranslationCommand, fingerprint [32]byte,
	) (AuthorTranslationReceipt, error)
}

// AuthorTranslationStore runs the write transaction and returns a commit failure to the caller.
type AuthorTranslationStore interface {
	TransactAuthorTranslation(ctx context.Context, work func(AuthorTranslationTransaction) error) error
}

// AuthorTranslationService applies authorized localized author commands.
type AuthorTranslationService struct{ store AuthorTranslationStore }

// NewAuthorTranslationService requires a transaction-owning storage port.
func NewAuthorTranslationService(store AuthorTranslationStore) (*AuthorTranslationService, error) {
	if store == nil {
		return nil, errAuthorTranslationStore
	}

	return &AuthorTranslationService{store: store}, nil
}

// Apply returns a stable receipt after current authority, the exact head and commit are confirmed.
func (service *AuthorTranslationService) Apply(
	ctx context.Context, authorization Authorization, command content.AuthorTranslationCommand,
) (AuthorTranslationReceipt, error) {
	if service == nil || service.store == nil {
		return AuthorTranslationReceipt{}, authorTranslationFailure(errAuthorTranslationStore)
	}

	err := localCommandContext(ctx)
	if err != nil {
		return AuthorTranslationReceipt{}, authorTranslationFailure(err)
	}

	fingerprint, err := command.Fingerprint()
	if err != nil {
		return AuthorTranslationReceipt{}, authorTranslationFailure(ErrInvalidAuthorTranslation)
	}

	principal, err := authorCommandPrincipal(ctx, authorization)
	if err != nil {
		return AuthorTranslationReceipt{}, authorTranslationFailure(err)
	}

	var receipt AuthorTranslationReceipt

	err = service.store.TransactAuthorTranslation(ctx, func(transaction AuthorTranslationTransaction) error {
		var acceptErr error

		receipt, acceptErr = acceptAuthorTranslation(ctx, transaction, principal, command, fingerprint)

		return acceptErr
	})
	if err != nil {
		return AuthorTranslationReceipt{}, authorTranslationFailure(err)
	}

	if !receipt.matches(command) {
		return AuthorTranslationReceipt{}, authorTranslationFailure(errAuthorTranslationStore)
	}

	return receipt, nil
}

func acceptAuthorTranslation(
	ctx context.Context, transaction AuthorTranslationTransaction, principal Principal,
	command content.AuthorTranslationCommand, fingerprint [32]byte,
) (AuthorTranslationReceipt, error) {
	actor, err := lockAuthorCommandActor(ctx, transaction, principal.ID())
	if err != nil {
		return AuthorTranslationReceipt{}, err
	}

	receipt, acceptedHash, replay, err := transaction.FindAuthorTranslationReceipt(ctx, actor, command.CommandID())
	if err != nil {
		return AuthorTranslationReceipt{}, fmt.Errorf("read author translation receipt: %w", err)
	}

	if replay {
		if acceptedHash != fingerprint {
			return AuthorTranslationReceipt{}, ErrCommandConflict
		}
	} else {
		receipt, err = writeAuthorTranslation(ctx, transaction, principal, command, fingerprint)
		if err != nil {
			return AuthorTranslationReceipt{}, err
		}
	}

	err = localCommandContext(ctx)
	if err != nil {
		return AuthorTranslationReceipt{}, err
	}

	if !receipt.matches(command) {
		return AuthorTranslationReceipt{}, errAuthorTranslationStore
	}

	return receipt, nil
}

func writeAuthorTranslation(
	ctx context.Context, transaction AuthorTranslationTransaction, principal Principal,
	command content.AuthorTranslationCommand, fingerprint [32]byte,
) (AuthorTranslationReceipt, error) {
	target := command.Target()

	head, found, err := transaction.LockAuthorTranslation(ctx, target.AuthorID, target.Locale)
	if err != nil {
		return AuthorTranslationReceipt{}, fmt.Errorf("lock author translation: %w", err)
	}

	err = checkAuthorTranslationHead(target, command.Action(), head, found)
	if err != nil {
		return AuthorTranslationReceipt{}, err
	}

	audit := AuditContext{RequestID: principal.RequestID()}

	receipt, err := transaction.AcceptAuthorTranslation(ctx, principal.ID(), audit, command, fingerprint)
	if err != nil {
		return AuthorTranslationReceipt{}, fmt.Errorf("accept author translation: %w", err)
	}

	return receipt, nil
}

func checkAuthorTranslationHead(
	target content.AuthorTranslationTarget, action content.AuthorTranslationAction, head AuthorHead, found bool,
) error {
	if !found {
		if action == content.AuthorTranslationAdd {
			return nil
		}

		return ErrAuthorTranslationNotFound
	}

	if !head.RevisionID.IsV7() || head.Version < 1 {
		return errAuthorTranslationStore
	}

	if head.RevisionID != target.ExpectedRevisionID || head.Version != target.ExpectedVersion {
		return AuthorTranslationStaleError{Current: head}
	}

	return nil
}

func authorTranslationFailure(cause error) error {
	return localCommandFailure(cause, ErrAuthorTranslationUnavailable, ErrForbidden, ErrUnauthenticated,
		ErrCommandConflict, ErrInvalidAuthorTranslation, ErrAuthorTranslationNotFound,
		ErrAuthorTranslationStale, ErrAuthorTranslationSource)
}
