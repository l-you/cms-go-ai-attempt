package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostCreationUnavailable identifies an internal creation or commit failure.
var ErrPostCreationUnavailable = errors.New("post creation unavailable")

// PostCreationReceipt identifies the post and its initial draft revisions.
type PostCreationReceipt struct {
	PostID           identifier.ID
	Locale           locale.Code
	GlobalRevisionID identifier.ID
	RevisionID       identifier.ID
}

func (receipt PostCreationReceipt) matches(command content.PostCreation) bool {
	return receipt.Locale == command.Locale() && receipt.PostID.IsV7() &&
		receipt.GlobalRevisionID.IsV7() && receipt.RevisionID.IsV7() &&
		receipt.GlobalRevisionID != receipt.RevisionID
}

// PostCreationTransaction holds actor authority and persists one post creation command.
type PostCreationTransaction interface {
	editorialActorLocker
	FindPostCreation(ctx context.Context, actor, commandID identifier.ID) (PostCreationReceipt, [32]byte, bool, error)
	// AcceptPostCreation writes the initial drafts, receipt and audit in the same transaction.
	AcceptPostCreation(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostCreation,
		fingerprint [32]byte, references []content.Reference,
	) (PostCreationReceipt, error)
}

// PostCreationStore controls transaction completion for post creation.
type PostCreationStore interface {
	TransactPostCreation(ctx context.Context, work func(PostCreationTransaction) error) error
}

// PostCreationService enforces authorization and repeatability for post creation.
type PostCreationService struct {
	flow editorialCommandFlow[content.PostCreation, PostCreationReceipt, PostCreationTransaction]
}

// NewPostCreationService binds the transaction store and canonical Markdown parser.
func NewPostCreationService(
	store PostCreationStore, references func(string) ([]content.Reference, error),
) (*PostCreationService, error) {
	if store == nil || references == nil {
		return nil, errEditorialCommandConfiguration
	}

	flow := editorialCommandFlow[content.PostCreation, PostCreationReceipt, PostCreationTransaction]{
		transact: store.TransactPostCreation,
		find:     PostCreationTransaction.FindPostCreation,
		accept: func(
			transaction PostCreationTransaction, ctx context.Context, actor identifier.ID, audit AuditContext,
			command content.PostCreation, fingerprint [32]byte,
		) (PostCreationReceipt, error) {
			links, err := references(command.Translation().Markdown())
			if err != nil {
				return PostCreationReceipt{}, fmt.Errorf("parse post creation references: %w", err)
			}

			return transaction.AcceptPostCreation(ctx, actor, audit, command, fingerprint, links)
		},
	}

	return &PostCreationService{flow: flow}, nil
}

// Create returns the accepted or replayed receipt after transaction commit.
func (service *PostCreationService) Create(
	ctx context.Context, authorization Authorization, command content.PostCreation,
) (PostCreationReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostCreationReceipt{}, ErrPostCreationUnavailable
	}

	var receipt PostCreationReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostCreation, &receipt)
	if err != nil {
		return PostCreationReceipt{}, localCommandFailure(err, ErrPostCreationUnavailable, content.ErrPostCreation,
			content.ErrMarkdownReference, ErrPostDraftNotFound, ErrPostDraftSlugTaken,
			ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
	}

	return receipt, nil
}
