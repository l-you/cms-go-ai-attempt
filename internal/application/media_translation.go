package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/media"
)

var (
	// ErrMediaTranslationNotFound identifies missing or deleted media.
	ErrMediaTranslationNotFound = errors.New("media not found")
	// ErrMediaTranslationLocale identifies a disabled or unavailable registry locale.
	ErrMediaTranslationLocale = errors.New("media locale unavailable")
	// ErrMediaTranslationStale identifies a changed or absent optimistic head.
	ErrMediaTranslationStale = errors.New("media translation head changed")
	// ErrMediaTranslationSource identifies a missing or wrong-scope restore snapshot.
	ErrMediaTranslationSource = errors.New("media translation source not found")
	// ErrMediaTranslationUnavailable redacts infrastructure and commit failures.
	ErrMediaTranslationUnavailable = errors.New("media translation unavailable")
)

// MediaTranslationReceipt returns the accepted scope and immutable original outcome.
type MediaTranslationReceipt struct {
	Scope     MediaTextScope
	Head      MetadataHead
	Unchanged bool
	RequestID string
}

// MediaTranslationTransaction holds the local actor lock while submitting a scoped command.
type MediaTranslationTransaction interface {
	editorialActorLocker
	// SubmitMediaTranslation returns matches=false for a reused command with changed input.
	SubmitMediaTranslation(
		ctx context.Context, actor identifier.ID, audit AuditContext, command media.TranslationCommand,
	) (MediaTranslationReceipt, bool, error)
}

// MediaTranslationStore returns successful effects after commit.
type MediaTranslationStore interface {
	TransactMediaTranslation(ctx context.Context, work func(MediaTranslationTransaction) error) error
}

// MediaTranslationService authorizes and applies immediate localized text changes.
type MediaTranslationService struct{ store MediaTranslationStore }

// NewMediaTranslationService binds the commit-owning store.
func NewMediaTranslationService(store MediaTranslationStore) (*MediaTranslationService, error) {
	if store == nil {
		return nil, ErrMediaTranslationUnavailable
	}

	return &MediaTranslationService{store: store}, nil
}

// Apply checks current authority on every attempt and returns the original outcome on an exact retry.
func (service *MediaTranslationService) Apply(
	ctx context.Context, authorization Authorization, command media.TranslationCommand,
) (MediaTranslationReceipt, error) {
	if service == nil || service.store == nil {
		return MediaTranslationReceipt{}, ErrMediaTranslationUnavailable
	}

	if !command.Valid() {
		return MediaTranslationReceipt{}, media.ErrInvalidTranslationCommand
	}

	principal, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MediaTranslationReceipt{}, mediaTranslationFailure(err)
	}

	if principal.RequestID() == "" || len(principal.RequestID()) > maximumAuditRequestIDBytes {
		return MediaTranslationReceipt{}, ErrMediaTranslationUnavailable
	}

	var receipt MediaTranslationReceipt

	err = service.store.TransactMediaTranslation(ctx, func(transaction MediaTranslationTransaction) error {
		actor, lockErr := lockCommandActor(ctx, transaction, principal.ID(), identity.ManageMedia)
		if lockErr != nil {
			return lockErr
		}

		receipt, lockErr = acceptMediaTranslation(ctx, transaction, actor, principal.audit, command)

		return lockErr
	})
	if err != nil {
		return MediaTranslationReceipt{}, mediaTranslationFailure(err)
	}

	return receipt, nil
}

func acceptMediaTranslation(
	ctx context.Context, transaction MediaTranslationTransaction, actor identifier.ID, audit AuditContext,
	command media.TranslationCommand,
) (MediaTranslationReceipt, error) {
	receipt, matches, err := transaction.SubmitMediaTranslation(ctx, actor, audit, command)
	if err != nil {
		return MediaTranslationReceipt{}, fmt.Errorf("submit media translation: %w", err)
	}

	if !matches {
		return MediaTranslationReceipt{}, ErrCommandConflict
	}

	if !receipt.valid(command) {
		return MediaTranslationReceipt{}, ErrMediaTranslationUnavailable
	}

	return receipt, nil
}

func (receipt MediaTranslationReceipt) valid(command media.TranslationCommand) bool {
	scope := MediaTextScope{MediaID: command.MediaID(), Locale: command.Locale()}
	if receipt.Scope != scope ||
		!receipt.Head.RevisionID.IsV7() || receipt.Head.RevisionID == command.SourceRevisionID() ||
		receipt.Head.Version < 1 || receipt.RequestID == "" || len(receipt.RequestID) > maximumAuditRequestIDBytes {
		return false
	}

	if receipt.Unchanged {
		return command.Action() == media.TranslationEdit && receipt.Head.Version == command.ExpectedVersion() &&
			receipt.Head.RevisionID == command.ExpectedRevisionID()
	}

	return receipt.Head.Version-1 == command.ExpectedVersion()
}

func mediaTranslationFailure(cause error) error {
	return localCommandFailure(cause, ErrMediaTranslationUnavailable, ErrUnauthenticated, ErrForbidden,
		ErrCommandConflict, ErrMediaTranslationNotFound, ErrMediaTranslationLocale,
		ErrMediaTranslationStale, ErrMediaTranslationSource)
}
