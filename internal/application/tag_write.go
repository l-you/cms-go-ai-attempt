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
	// ErrInvalidTagWrite identifies an unconstructed scoped tag command.
	ErrInvalidTagWrite = errors.New("invalid tag write")
	// ErrTagWriteNotFound identifies an absent tag or localized head.
	ErrTagWriteNotFound = errors.New("tag scope not found")
	// ErrTagWriteStale identifies a changed optimistic precondition.
	ErrTagWriteStale = errors.New("tag head changed")
	// ErrTagRetired rejects writes requiring a live tag.
	ErrTagRetired = errors.New("tag is retired")
	// ErrTagRestoreSource identifies a missing or wrong-scope restore revision.
	ErrTagRestoreSource = errors.New("tag restore source not found")
	// ErrTagWriteUnavailable redacts infrastructure and commit failures.
	ErrTagWriteUnavailable = errors.New("tag write unavailable")
	errTagWriteStore       = errors.New("invalid tag write store or receipt")
)

// TagWriteState combines the scoped head with the owning tag's retirement state.
type TagWriteState struct {
	Head    MetadataHead
	Retired bool
}

// TagWriteStaleError exposes current revision metadata after an optimistic conflict.
type TagWriteStaleError struct{ Current TagWriteState }

func (failure TagWriteStaleError) Error() string { return ErrTagWriteStale.Error() }
func (failure TagWriteStaleError) Unwrap() error { return ErrTagWriteStale }

// TagWriteReceipt records the resulting immutable shared or localized snapshot.
type TagWriteReceipt struct {
	TagID  identifier.ID
	Locale locale.Code
	State  TagWriteState
}

func (receipt TagWriteReceipt) matches(command content.TagWriteCommand) bool {
	target := command.Target()
	if receipt.TagID != target.TagID || receipt.Locale != target.Locale ||
		!matchesTagWriteHead(receipt.State.Head, command) {
		return false
	}

	switch command.Action() {
	case content.TagEdit, content.TagAddLocale:
		return !receipt.State.Retired
	case content.TagRestore:
		return target.Shared() || !receipt.State.Retired
	case content.TagRetire:
		return receipt.State.Retired
	default:
		return false
	}
}

func matchesTagWriteHead(head MetadataHead, command content.TagWriteCommand) bool {
	if !head.RevisionID.IsV7() || head.Version < 1 || head.RevisionID == command.SourceRevisionID() {
		return false
	}

	target := command.Target()
	if head.RevisionID == target.ExpectedRevisionID {
		return command.Action() == content.TagEdit && head.Version == target.ExpectedVersion
	}

	return head.Version-1 == target.ExpectedVersion
}

// TagWriteTransaction holds the actor and owning tag locks through commit.
type TagWriteTransaction interface {
	editorialActorLocker
	FindTagWriteReceipt(
		ctx context.Context, actor, commandID identifier.ID,
	) (TagWriteReceipt, [32]byte, bool, error)
	// LockTagWrite locks the tag first, including retired tags, then reads the exact scope.
	// A missing tag is an error. A missing localized head returns found=false with retirement state.
	LockTagWrite(ctx context.Context, tagID identifier.ID, code locale.Code) (TagWriteState, bool, error)
	// AcceptTagWrite resolves restore sources in the exact scope and commits all effects with the receipt.
	AcceptTagWrite(
		ctx context.Context, actor identifier.ID, audit AuditContext,
		command content.TagWriteCommand, fingerprint [32]byte,
	) (TagWriteReceipt, error)
}

// TagWriteStore owns transaction commit and reports failures before acceptance.
type TagWriteStore interface {
	TransactTagWrite(ctx context.Context, work func(TagWriteTransaction) error) error
}

// TagWriteService guards scoped tag edits, locale additions, restore and retirement.
type TagWriteService struct{ store TagWriteStore }

// NewTagWriteService requires a transaction-owning storage port.
func NewTagWriteService(store TagWriteStore) (*TagWriteService, error) {
	if store == nil {
		return nil, errTagWriteStore
	}

	return &TagWriteService{store: store}, nil
}

// Apply rechecks current authority and returns a stable receipt only after commit.
func (service *TagWriteService) Apply(
	ctx context.Context, authorization Authorization, command content.TagWriteCommand,
) (TagWriteReceipt, error) {
	if service == nil || service.store == nil {
		return TagWriteReceipt{}, tagWriteFailure(errTagWriteStore)
	}

	flow := editorialCommandFlow[content.TagWriteCommand, TagWriteReceipt, TagWriteTransaction]{
		transact: service.store.TransactTagWrite,
		find:     TagWriteTransaction.FindTagWriteReceipt,
		accept: func(
			transaction TagWriteTransaction, workContext context.Context, actor identifier.ID, audit AuditContext,
			request content.TagWriteCommand, fingerprint [32]byte,
		) (TagWriteReceipt, error) {
			return acceptNewTagWrite(workContext, transaction, actor, audit, request, fingerprint)
		},
	}

	var receipt TagWriteReceipt

	err := flow.apply(ctx, authorization, command, ErrInvalidTagWrite, &receipt)
	if err != nil {
		return TagWriteReceipt{}, tagWriteFailure(err)
	}

	return receipt, nil
}

func acceptNewTagWrite(
	ctx context.Context, transaction TagWriteTransaction, actor identifier.ID, audit AuditContext,
	command content.TagWriteCommand, fingerprint [32]byte,
) (TagWriteReceipt, error) {
	target := command.Target()

	current, found, err := transaction.LockTagWrite(ctx, target.TagID, target.Locale)
	if err != nil {
		return TagWriteReceipt{}, fmt.Errorf("lock tag write: %w", err)
	}

	err = checkTagWritePresence(current.Head, found, command.Action())
	if err != nil {
		return TagWriteReceipt{}, err
	}

	if found && (current.Head.RevisionID != target.ExpectedRevisionID || current.Head.Version != target.ExpectedVersion) {
		return TagWriteReceipt{}, TagWriteStaleError{Current: current}
	}

	if current.Retired && (!target.Shared() || command.Action() != content.TagRestore) {
		return TagWriteReceipt{}, ErrTagRetired
	}

	receipt, err := transaction.AcceptTagWrite(ctx, actor, audit, command, fingerprint)
	if err != nil {
		return TagWriteReceipt{}, fmt.Errorf("accept tag write: %w", err)
	}

	return receipt, nil
}

func checkTagWritePresence(head MetadataHead, found bool, action content.TagWriteAction) error {
	if !found {
		if action == content.TagAddLocale {
			return nil
		}

		return ErrTagWriteNotFound
	}

	if !head.RevisionID.IsV7() || head.Version < 1 {
		return errTagWriteStore
	}

	return nil
}

func tagWriteFailure(cause error) error {
	return localCommandFailure(cause, ErrTagWriteUnavailable, ErrForbidden, ErrUnauthenticated, ErrCommandConflict,
		ErrInvalidTagWrite, ErrTagWriteNotFound, ErrTagWriteStale, ErrTagRetired, ErrTagRestoreSource, ErrTagIdentifierTaken)
}
