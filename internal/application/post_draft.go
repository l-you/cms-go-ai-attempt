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
	// ErrPostDraftUnavailable identifies an internal save or commit failure.
	ErrPostDraftUnavailable = errors.New("post draft save unavailable")
	// ErrPostDraftStale identifies a changed expected draft head.
	ErrPostDraftStale = errors.New("post draft head changed")
	// ErrPostDraftNotFound identifies an unavailable post or locale.
	ErrPostDraftNotFound = errors.New("post draft scope unavailable")
	// ErrPostDraftSlugTaken identifies a slug reserved in the same locale.
	ErrPostDraftSlugTaken = errors.New("post draft slug is reserved")
)

// PostDraftReceipt identifies the accepted localized revision.
type PostDraftReceipt struct {
	PostID identifier.ID
	Locale locale.Code
	Head   MetadataHead
}

func (receipt PostDraftReceipt) matches(command content.PostDraftCommand) bool {
	input := command.Input()

	return receipt.PostID == input.PostID && receipt.Locale == input.Translation.Locale() &&
		receipt.Head.RevisionID.IsV7() && receipt.Head.RevisionID != input.ExpectedRevisionID && receipt.Head.Version > 1
}

// PostDraftTransaction holds actor authority and persists one localized draft command.
type PostDraftTransaction interface {
	editorialActorLocker
	FindPostDraft(ctx context.Context, actor, commandID identifier.ID) (PostDraftReceipt, [32]byte, bool, error)
	// AcceptPostDraft checks the current head and locale and commits the revision, receipt and audit together.
	AcceptPostDraft(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostDraftCommand,
		fingerprint [32]byte, references []content.Reference,
	) (PostDraftReceipt, error)
}

// PostDraftStore controls transaction completion for localized saves.
type PostDraftStore interface {
	TransactPostDraft(ctx context.Context, work func(PostDraftTransaction) error) error
}

// PostDraftService enforces authorization and repeatability for localized saves.
type PostDraftService struct {
	flow editorialCommandFlow[content.PostDraftCommand, PostDraftReceipt, PostDraftTransaction]
}

// NewPostDraftService binds the transaction store and canonical Markdown parser.
func NewPostDraftService(
	store PostDraftStore, references func(string) ([]content.Reference, error),
) (*PostDraftService, error) {
	if store == nil || references == nil {
		return nil, errEditorialCommandConfiguration
	}

	return &PostDraftService{flow: editorialCommandFlow[content.PostDraftCommand, PostDraftReceipt, PostDraftTransaction]{
		transact: store.TransactPostDraft,
		find:     PostDraftTransaction.FindPostDraft,
		accept: func(
			transaction PostDraftTransaction, ctx context.Context, actor identifier.ID, audit AuditContext,
			command content.PostDraftCommand, fingerprint [32]byte,
		) (PostDraftReceipt, error) {
			links, err := references(command.Input().Translation.Markdown())
			if err != nil {
				return PostDraftReceipt{}, fmt.Errorf("parse post draft references: %w", err)
			}

			return transaction.AcceptPostDraft(ctx, actor, audit, command, fingerprint, links)
		},
	}}, nil
}

// Apply returns the accepted or replayed receipt after transaction commit.
func (service *PostDraftService) Apply(
	ctx context.Context, authorization Authorization, command content.PostDraftCommand,
) (PostDraftReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostDraftReceipt{}, ErrPostDraftUnavailable
	}

	var receipt PostDraftReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostDraftCommand, &receipt)
	if err != nil {
		return PostDraftReceipt{}, localCommandFailure(err, ErrPostDraftUnavailable, content.ErrPostDraftCommand,
			content.ErrMarkdownReference, ErrPostDraftStale, ErrPostDraftNotFound, ErrPostDraftSlugTaken,
			ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
	}

	return receipt, nil
}
