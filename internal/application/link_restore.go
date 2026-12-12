package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var (
	// ErrInvalidExternalLinkRestore identifies an unconstructed command.
	ErrInvalidExternalLinkRestore = errors.New("invalid external link restore")
	// ErrExternalLinkRestoreNotFound identifies an absent current shared or localized head.
	ErrExternalLinkRestoreNotFound = errors.New("external link scope not found")
	// ErrExternalLinkRestoreSource identifies an absent or ineligible historical source.
	ErrExternalLinkRestoreSource = errors.New("external link restore source not found")
	// ErrExternalLinkRestoreStale identifies a changed optimistic precondition.
	ErrExternalLinkRestoreStale = errors.New("external link head changed")
	// ErrExternalLinkRestoreRetired rejects a localized restore against a retired link.
	ErrExternalLinkRestoreRetired = errors.New("external link is retired")
	// ErrExternalLinkRestoreUnavailable redacts infrastructure and commit diagnostics.
	ErrExternalLinkRestoreUnavailable = errors.New("external link restore unavailable")
	errExternalLinkRestoreStore       = errors.New("invalid external link restore store")
)

// ExternalLinkRestoreState includes the current scope and shared retirement state.
type ExternalLinkRestoreState struct {
	Head    MetadataHead
	Retired bool
}

// ExternalLinkRestoreStaleError reports the current scoped revision after a conflict.
type ExternalLinkRestoreStaleError struct{ Current ExternalLinkRestoreState }

func (failure ExternalLinkRestoreStaleError) Error() string {
	return ErrExternalLinkRestoreStale.Error()
}
func (failure ExternalLinkRestoreStaleError) Unwrap() error { return ErrExternalLinkRestoreStale }

// ExternalLinkRestoreReceipt identifies the newly appended revision.
type ExternalLinkRestoreReceipt struct {
	LinkID identifier.ID
	Locale locale.Code
	State  ExternalLinkRestoreState
}

func (receipt ExternalLinkRestoreReceipt) matches(command content.ExternalLinkRestore) bool {
	target, head := command.Target(), receipt.State.Head

	return receipt.LinkID == target.LinkID && receipt.Locale == target.Locale &&
		head.RevisionID.IsV7() && head.RevisionID != target.ExpectedRevisionID &&
		head.RevisionID != command.SourceRevisionID() && head.Version > 1 &&
		head.Version-1 == target.ExpectedVersion && (target.Locale == "" || !receipt.State.Retired)
}

// ExternalLinkRestoreTransaction holds the actor and owning link locks through commit.
type ExternalLinkRestoreTransaction interface {
	editorialActorLocker
	FindExternalLinkRestore(
		ctx context.Context, actor, commandID identifier.ID,
	) (ExternalLinkRestoreReceipt, [32]byte, bool, error)
	// LockExternalLinkRestore locks the owning link before reading the exact head.
	LockExternalLinkRestore(
		ctx context.Context, linkID identifier.ID, code locale.Code,
	) (ExternalLinkRestoreState, bool, error)
	// AcceptExternalLinkRestore verifies the source and persists the snapshot, receipt and audit.
	AcceptExternalLinkRestore(
		ctx context.Context, actor identifier.ID, audit AuditContext,
		command content.ExternalLinkRestore, fingerprint [32]byte,
	) (ExternalLinkRestoreReceipt, error)
}

// ExternalLinkRestoreStore owns transaction completion and rollback.
type ExternalLinkRestoreStore interface {
	TransactExternalLinkRestore(ctx context.Context, work func(ExternalLinkRestoreTransaction) error) error
}

// ExternalLinkRestoreService enforces editorial restore and idempotency policy.
type ExternalLinkRestoreService struct {
	flow editorialCommandFlow[content.ExternalLinkRestore, ExternalLinkRestoreReceipt, ExternalLinkRestoreTransaction]
}

// NewExternalLinkRestoreService binds the transactional restore port.
func NewExternalLinkRestoreService(store ExternalLinkRestoreStore) (*ExternalLinkRestoreService, error) {
	if store == nil {
		return nil, errExternalLinkRestoreStore
	}

	return &ExternalLinkRestoreService{flow: editorialCommandFlow[
		content.ExternalLinkRestore, ExternalLinkRestoreReceipt, ExternalLinkRestoreTransaction,
	]{
		transact: store.TransactExternalLinkRestore,
		find:     ExternalLinkRestoreTransaction.FindExternalLinkRestore,
		accept: func(
			transaction ExternalLinkRestoreTransaction, ctx context.Context, actor identifier.ID, audit AuditContext,
			command content.ExternalLinkRestore, fingerprint [32]byte,
		) (ExternalLinkRestoreReceipt, error) {
			return acceptExternalLinkRestore(ctx, transaction, actor, audit, command, fingerprint)
		},
	}}, nil
}

// Restore returns the recorded head only after successful commit.
func (service *ExternalLinkRestoreService) Restore(
	ctx context.Context, authorization Authorization, command content.ExternalLinkRestore,
) (ExternalLinkRestoreReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return ExternalLinkRestoreReceipt{}, ErrExternalLinkRestoreUnavailable
	}

	var receipt ExternalLinkRestoreReceipt

	err := service.flow.apply(ctx, authorization, command, ErrInvalidExternalLinkRestore, &receipt)
	if err != nil {
		return ExternalLinkRestoreReceipt{}, externalLinkRestoreFailure(err)
	}

	return receipt, nil
}

func acceptExternalLinkRestore(
	ctx context.Context, transaction ExternalLinkRestoreTransaction, actor identifier.ID, audit AuditContext,
	command content.ExternalLinkRestore, fingerprint [32]byte,
) (ExternalLinkRestoreReceipt, error) {
	target := command.Target()

	current, found, err := transaction.LockExternalLinkRestore(ctx, target.LinkID, target.Locale)
	if err != nil {
		return ExternalLinkRestoreReceipt{}, fmt.Errorf("lock external link restore: %w", err)
	}

	if !found {
		return ExternalLinkRestoreReceipt{}, ErrExternalLinkRestoreNotFound
	}

	if !current.Head.RevisionID.IsV7() || current.Head.Version < 1 {
		return ExternalLinkRestoreReceipt{}, errExternalLinkRestoreStore
	}

	if current.Head.RevisionID != target.ExpectedRevisionID || current.Head.Version != target.ExpectedVersion {
		return ExternalLinkRestoreReceipt{}, ExternalLinkRestoreStaleError{Current: current}
	}

	if current.Retired && target.Locale != "" {
		return ExternalLinkRestoreReceipt{}, ErrExternalLinkRestoreRetired
	}

	receipt, err := transaction.AcceptExternalLinkRestore(ctx, actor, audit, command, fingerprint)
	if err != nil {
		return ExternalLinkRestoreReceipt{}, fmt.Errorf("append restored link revision: %w", err)
	}

	return receipt, nil
}

func externalLinkRestoreFailure(cause error) error {
	return localCommandFailure(cause, ErrExternalLinkRestoreUnavailable, ErrInvalidExternalLinkRestore,
		ErrExternalLinkRestoreNotFound, ErrExternalLinkRestoreSource, ErrExternalLinkRestoreStale,
		ErrExternalLinkRestoreRetired, ErrExternalLinkTargetTaken, ErrExternalLinkReferenced,
		ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
}
