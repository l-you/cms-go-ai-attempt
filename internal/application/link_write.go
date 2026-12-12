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
	// ErrInvalidExternalLinkWrite identifies an unconstructed command.
	ErrInvalidExternalLinkWrite = errors.New("invalid external link write")
	// ErrExternalLinkWriteNotFound identifies an absent link or title scope.
	ErrExternalLinkWriteNotFound = errors.New("external link scope not found")
	// ErrExternalLinkWriteStale identifies a changed expected head.
	ErrExternalLinkWriteStale = errors.New("external link head changed")
	// ErrExternalLinkWriteRetired rejects writes to a retired link.
	ErrExternalLinkWriteRetired = errors.New("external link is retired")
	// ErrExternalLinkWriteLocaleDisabled rejects writes to an unavailable locale.
	ErrExternalLinkWriteLocaleDisabled = errors.New("external link locale is disabled")
	// ErrExternalLinkReferenced rejects retirement when an active publication uses the link.
	ErrExternalLinkReferenced = errors.New("external link is used by a publication")
	// ErrExternalLinkWriteUnavailable redacts storage and commit errors.
	ErrExternalLinkWriteUnavailable = errors.New("external link write unavailable")
)

// ExternalLinkWriteState describes the locked link and its requested scope.
type ExternalLinkWriteState struct {
	Head          MetadataHead
	HasHead       bool
	Retired       bool
	LocaleEnabled bool
}

// ExternalLinkWriteStaleError carries the current scoped head.
type ExternalLinkWriteStaleError struct{ Current MetadataHead }

func (failure ExternalLinkWriteStaleError) Error() string { return ErrExternalLinkWriteStale.Error() }
func (failure ExternalLinkWriteStaleError) Unwrap() error { return ErrExternalLinkWriteStale }

// ExternalLinkWriteReceipt describes the immutable accepted revision.
type ExternalLinkWriteReceipt struct {
	LinkID  identifier.ID
	Locale  locale.Code
	Head    MetadataHead
	Retired bool
}

func (receipt ExternalLinkWriteReceipt) matches(command content.ExternalLinkWrite) bool {
	target := command.Target()

	return receipt.LinkID == target.LinkID && receipt.Locale == target.Locale &&
		receipt.Head.RevisionID.IsV7() && receipt.Head.RevisionID != target.ExpectedRevisionID &&
		receipt.Head.Version > 0 && receipt.Head.Version-1 == target.ExpectedVersion &&
		receipt.Retired == (command.Action() == content.ExternalLinkRetire)
}

// ExternalLinkWriteTransaction holds authority and link locks through commit.
type ExternalLinkWriteTransaction interface {
	editorialActorLocker
	FindExternalLinkWrite(
		ctx context.Context, actor, commandID identifier.ID,
	) (ExternalLinkWriteReceipt, [32]byte, bool, error)
	// LockExternalLinkWrite locks the link before reading the scope and locale eligibility.
	// An absent link returns ErrExternalLinkWriteNotFound, while an absent title has HasHead=false.
	// Locale eligibility must remain stable through commit for localized writes.
	LockExternalLinkWrite(ctx context.Context, linkID identifier.ID, code locale.Code) (ExternalLinkWriteState, error)
	// AcceptExternalLinkWrite appends the revision, receipt and audit in the same transaction.
	AcceptExternalLinkWrite(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.ExternalLinkWrite, fingerprint [32]byte,
	) (ExternalLinkWriteReceipt, error)
}

// ExternalLinkWriteStore owns transaction completion.
type ExternalLinkWriteStore interface {
	TransactExternalLinkWrite(ctx context.Context, work func(ExternalLinkWriteTransaction) error) error
}

// ExternalLinkWriteService enforces scoped edit, locale addition and retirement policy.
type ExternalLinkWriteService struct {
	flow editorialCommandFlow[content.ExternalLinkWrite, ExternalLinkWriteReceipt, ExternalLinkWriteTransaction]
}

// NewExternalLinkWriteService binds the existing editorial transaction flow.
func NewExternalLinkWriteService(store ExternalLinkWriteStore) (*ExternalLinkWriteService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	return &ExternalLinkWriteService{flow: editorialCommandFlow[
		content.ExternalLinkWrite, ExternalLinkWriteReceipt, ExternalLinkWriteTransaction,
	]{
		transact: store.TransactExternalLinkWrite,
		find:     ExternalLinkWriteTransaction.FindExternalLinkWrite,
		accept: func(
			transaction ExternalLinkWriteTransaction, ctx context.Context, actor identifier.ID, audit AuditContext,
			command content.ExternalLinkWrite, fingerprint [32]byte,
		) (ExternalLinkWriteReceipt, error) {
			target := command.Target()

			state, err := transaction.LockExternalLinkWrite(ctx, target.LinkID, target.Locale)
			if err != nil {
				return ExternalLinkWriteReceipt{}, fmt.Errorf("lock external link write: %w", err)
			}

			err = checkExternalLinkWriteHead(state, target, command.Action() == content.ExternalLinkAddLocale)
			if err != nil {
				return ExternalLinkWriteReceipt{}, err
			}

			return transaction.AcceptExternalLinkWrite(ctx, actor, audit, command, fingerprint)
		},
	}}, nil
}

// Apply returns the accepted revision only after successful commit.
func (service *ExternalLinkWriteService) Apply(
	ctx context.Context, authorization Authorization, command content.ExternalLinkWrite,
) (ExternalLinkWriteReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return ExternalLinkWriteReceipt{}, ErrExternalLinkWriteUnavailable
	}

	var receipt ExternalLinkWriteReceipt

	err := service.flow.apply(ctx, authorization, command, ErrInvalidExternalLinkWrite, &receipt)
	if err != nil {
		return ExternalLinkWriteReceipt{}, externalLinkWriteFailure(err)
	}

	return receipt, nil
}

func checkExternalLinkWriteHead(
	state ExternalLinkWriteState, target content.ExternalLinkWriteTarget, addLocale bool,
) error {
	if state.Retired {
		return ErrExternalLinkWriteRetired
	}

	if target.Locale != "" && !state.LocaleEnabled {
		return ErrExternalLinkWriteLocaleDisabled
	}

	if !state.HasHead {
		if addLocale {
			return nil
		}

		return ErrExternalLinkWriteNotFound
	}

	if !state.Head.RevisionID.IsV7() || state.Head.Version < 1 {
		return errEditorialReceipt
	}

	expected := MetadataHead{RevisionID: target.ExpectedRevisionID, Version: target.ExpectedVersion}
	if state.Head != expected {
		return ExternalLinkWriteStaleError{Current: state.Head}
	}

	return nil
}

func externalLinkWriteFailure(cause error) error {
	return localCommandFailure(cause, ErrExternalLinkWriteUnavailable, ErrInvalidExternalLinkWrite,
		ErrExternalLinkWriteNotFound, ErrExternalLinkWriteStale, ErrExternalLinkWriteRetired,
		ErrExternalLinkWriteLocaleDisabled, ErrExternalLinkTargetTaken, ErrExternalLinkReferenced,
		ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
}
