package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var (
	// ErrInvalidAuthorSharedCommand identifies an unconstructed shared author command.
	ErrInvalidAuthorSharedCommand = errors.New("invalid shared author command")
	// ErrAuthorSharedNotFound identifies an absent author.
	ErrAuthorSharedNotFound = errors.New("author not found")
	// ErrAuthorSharedSource identifies a missing or wrong-scope shared restore source.
	ErrAuthorSharedSource = errors.New("shared author restore source not found")
	// ErrAuthorSharedRetired rejects a new edit or retirement of an already retired author.
	ErrAuthorSharedRetired = errors.New("author is retired")
	// ErrAuthorSharedReferenced identifies an author used by retained post revisions.
	ErrAuthorSharedReferenced = errors.New("author is referenced by retained posts")
	// ErrAuthorSharedStale identifies a changed optimistic precondition.
	ErrAuthorSharedStale = errors.New("shared author head changed")
	// ErrAuthorSharedUnavailable redacts failed persistence and commit diagnostics.
	ErrAuthorSharedUnavailable = errors.New("shared author command unavailable")
	errAuthorSharedStore       = errors.New("invalid shared author store or receipt")
)

// AuthorSharedState identifies the shared head and its retirement status.
type AuthorSharedState struct {
	Head    AuthorHead
	Retired bool
}

// AuthorSharedStaleError carries the locked head metadata without exposing profile fields.
type AuthorSharedStaleError struct{ Current AuthorSharedState }

func (failure AuthorSharedStaleError) Error() string { return ErrAuthorSharedStale.Error() }
func (failure AuthorSharedStaleError) Unwrap() error { return ErrAuthorSharedStale }

// AuthorSharedReceipt identifies the resulting immutable snapshot.
type AuthorSharedReceipt struct {
	AuthorID identifier.ID
	State    AuthorSharedState
}

func (receipt AuthorSharedReceipt) matches(command content.AuthorSharedCommand) bool {
	target, head := command.Target(), receipt.State.Head
	if receipt.AuthorID != target.AuthorID || !matchesSharedAuthorHead(head, target, command.Action()) {
		return false
	}

	switch command.Action() {
	case content.AuthorSharedEdit:
		return !receipt.State.Retired
	case content.AuthorSharedRestore:
		return head.RevisionID != command.SourceRevisionID()
	case content.AuthorSharedRetire:
		return receipt.State.Retired
	default:
		return false
	}
}

func matchesSharedAuthorHead(
	head AuthorHead, target content.AuthorSharedTarget, action content.AuthorSharedAction,
) bool {
	if !head.RevisionID.IsV7() || head.Version < 1 {
		return false
	}

	if head.RevisionID == target.ExpectedRevisionID {
		return action == content.AuthorSharedEdit && head.Version == target.ExpectedVersion
	}

	return head.Version-1 == target.ExpectedVersion
}

// AuthorSharedTransaction holds the actor and author locks until commit.
type AuthorSharedTransaction interface {
	editorialActorLocker
	FindAuthorSharedReceipt(
		ctx context.Context, actor, commandID identifier.ID,
	) (AuthorSharedReceipt, [32]byte, bool, error)
	// LockAuthorShared takes the same author lock as localized writes and includes retired authors.
	LockAuthorShared(ctx context.Context, authorID identifier.ID) (AuthorSharedState, bool, error)
	// AcceptAuthorShared resolves same-author restore sources and persists the receipt with all effects.
	AcceptAuthorShared(
		ctx context.Context, actor identifier.ID, audit AuditContext,
		command content.AuthorSharedCommand, fingerprint [32]byte,
	) (AuthorSharedReceipt, error)
}

// AuthorSharedStore owns the transaction and reports a commit failure before returning a receipt.
type AuthorSharedStore interface {
	TransactAuthorShared(ctx context.Context, work func(AuthorSharedTransaction) error) error
}

// AuthorSharedService guards shared author edits, restores and retirement.
type AuthorSharedService struct{ store AuthorSharedStore }

// NewAuthorSharedService requires a transaction-owning storage port.
func NewAuthorSharedService(store AuthorSharedStore) (*AuthorSharedService, error) {
	if store == nil {
		return nil, errAuthorSharedStore
	}

	return &AuthorSharedService{store: store}, nil
}

// Apply returns a stable receipt after verifying authority, the shared head and commit.
func (service *AuthorSharedService) Apply(
	ctx context.Context, authorization Authorization, command content.AuthorSharedCommand,
) (AuthorSharedReceipt, error) {
	if service == nil || service.store == nil {
		return AuthorSharedReceipt{}, authorSharedFailure(errAuthorSharedStore)
	}

	principal, fingerprint, err := prepareEditorialCommand(
		ctx, authorization, command.Fingerprint, ErrInvalidAuthorSharedCommand,
	)
	if err != nil {
		return AuthorSharedReceipt{}, authorSharedFailure(err)
	}

	var receipt AuthorSharedReceipt

	err = service.store.TransactAuthorShared(ctx, func(transaction AuthorSharedTransaction) error {
		var acceptErr error

		receipt, acceptErr = acceptAuthorShared(ctx, transaction, principal, command, fingerprint)

		return acceptErr
	})
	if err != nil {
		return AuthorSharedReceipt{}, authorSharedFailure(err)
	}

	if !receipt.matches(command) {
		return AuthorSharedReceipt{}, authorSharedFailure(errAuthorSharedStore)
	}

	return receipt, nil
}

func acceptAuthorShared(
	ctx context.Context, transaction AuthorSharedTransaction, principal Principal,
	command content.AuthorSharedCommand, fingerprint [32]byte,
) (AuthorSharedReceipt, error) {
	actor, err := lockEditorialActor(ctx, transaction, principal.ID())
	if err != nil {
		return AuthorSharedReceipt{}, err
	}

	receipt, hash, replay, err := transaction.FindAuthorSharedReceipt(ctx, actor, command.CommandID())
	if err != nil {
		return AuthorSharedReceipt{}, fmt.Errorf("read shared author receipt: %w", err)
	}

	if replay {
		if hash != fingerprint {
			return AuthorSharedReceipt{}, ErrCommandConflict
		}
	} else {
		receipt, err = writeAuthorShared(ctx, transaction, principal, command, fingerprint)
		if err != nil {
			return AuthorSharedReceipt{}, err
		}
	}

	err = localCommandContext(ctx)
	if err != nil {
		return AuthorSharedReceipt{}, err
	}

	if !receipt.matches(command) {
		return AuthorSharedReceipt{}, errAuthorSharedStore
	}

	return receipt, nil
}

func writeAuthorShared(
	ctx context.Context, transaction AuthorSharedTransaction, principal Principal,
	command content.AuthorSharedCommand, fingerprint [32]byte,
) (AuthorSharedReceipt, error) {
	target := command.Target()

	current, found, err := transaction.LockAuthorShared(ctx, target.AuthorID)
	if err != nil {
		return AuthorSharedReceipt{}, fmt.Errorf("lock shared author: %w", err)
	}

	if !found {
		return AuthorSharedReceipt{}, ErrAuthorSharedNotFound
	}

	head := current.Head
	if !head.RevisionID.IsV7() || head.Version < 1 {
		return AuthorSharedReceipt{}, errAuthorSharedStore
	}

	if head.RevisionID != target.ExpectedRevisionID || head.Version != target.ExpectedVersion {
		return AuthorSharedReceipt{}, AuthorSharedStaleError{Current: current}
	}

	if current.Retired && command.Action() != content.AuthorSharedRestore {
		return AuthorSharedReceipt{}, ErrAuthorSharedRetired
	}

	receipt, err := transaction.AcceptAuthorShared(ctx, principal.ID(),
		AuditContext{RequestID: principal.RequestID()}, command, fingerprint)
	if err != nil {
		return AuthorSharedReceipt{}, fmt.Errorf("accept shared author command: %w", err)
	}

	return receipt, nil
}

func authorSharedFailure(cause error) error {
	return localCommandFailure(cause, ErrAuthorSharedUnavailable, ErrForbidden, ErrUnauthenticated,
		ErrCommandConflict, ErrInvalidAuthorSharedCommand, ErrAuthorSharedNotFound, ErrAuthorSharedSource,
		ErrAuthorSharedRetired, ErrAuthorSharedStale, ErrAuthorSharedReferenced,
		ErrAuthorSlugTaken, ErrAuthorReferenceUnavailable)
}
