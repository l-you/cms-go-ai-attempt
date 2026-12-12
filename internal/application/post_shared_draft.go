package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ErrPostSharedDraftUnavailable identifies an internal save or commit failure.
var ErrPostSharedDraftUnavailable = errors.New("shared draft save unavailable")

// PostSharedDraftReceipt identifies the accepted shared draft revision.
type PostSharedDraftReceipt struct {
	PostID identifier.ID
	Head   MetadataHead
}

func (receipt PostSharedDraftReceipt) matches(command content.PostSharedDraft) bool {
	return receipt.PostID == command.PostID() && receipt.Head.RevisionID.IsV7() &&
		receipt.Head.RevisionID != command.ExpectedRevisionID() && receipt.Head.Version > 1
}

// PostSharedDraftTransaction holds actor authority and persists one post creation command.
type PostSharedDraftTransaction interface {
	editorialActorLocker
	FindPostSharedDraft(
		ctx context.Context, actor, commandID identifier.ID,
	) (PostSharedDraftReceipt, [32]byte, bool, error)
	// AcceptPostSharedDraft writes the shared draft, receipt and audit in the same transaction.
	AcceptPostSharedDraft(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostSharedDraft,
		fingerprint [32]byte,
	) (PostSharedDraftReceipt, error)
}

// PostSharedDraftStore controls transaction completion for post creation.
type PostSharedDraftStore interface {
	TransactPostSharedDraft(ctx context.Context, work func(PostSharedDraftTransaction) error) error
}

// PostSharedDraftService enforces authorization and repeatability for post creation.
type PostSharedDraftService struct {
	flow editorialCommandFlow[content.PostSharedDraft, PostSharedDraftReceipt, PostSharedDraftTransaction]
}

// NewPostSharedDraftService binds the transaction store.
func NewPostSharedDraftService(store PostSharedDraftStore) (*PostSharedDraftService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	flow := editorialCommandFlow[content.PostSharedDraft, PostSharedDraftReceipt, PostSharedDraftTransaction]{
		transact: store.TransactPostSharedDraft,
		find:     PostSharedDraftTransaction.FindPostSharedDraft,
		accept:   PostSharedDraftTransaction.AcceptPostSharedDraft,
	}

	return &PostSharedDraftService{flow: flow}, nil
}

// Apply returns the accepted or replayed receipt after transaction commit.
func (service *PostSharedDraftService) Apply(
	ctx context.Context, authorization Authorization, command content.PostSharedDraft,
) (PostSharedDraftReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostSharedDraftReceipt{}, ErrPostSharedDraftUnavailable
	}

	var receipt PostSharedDraftReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostSharedDraft, &receipt)
	if err != nil {
		return PostSharedDraftReceipt{}, localCommandFailure(err, ErrPostSharedDraftUnavailable, content.ErrPostSharedDraft,
			ErrPostDraftNotFound, ErrPostDraftStale,
			ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
	}

	return receipt, nil
}
