package application

import (
	"context"
	"errors"
	"time"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ErrPostDeleteUnavailable identifies an internal deletion or commit failure.
var ErrPostDeleteUnavailable = errors.New("post deletion unavailable")

// ErrPostDeleteReferenced identifies a post needed by retained canonical links.
var ErrPostDeleteReferenced = errors.New("post deletion conflicts with retained references")

// PostDeleteReceipt reports one committed soft deletion.
type PostDeleteReceipt struct {
	PostID    identifier.ID
	DeletedAt time.Time
}

func (receipt PostDeleteReceipt) matches(command content.PostDelete) bool {
	return receipt.PostID == command.PostID() && !receipt.DeletedAt.IsZero()
}

// PostDeleteTransaction owns the actor lock, exact replay, and atomic deletion.
type PostDeleteTransaction interface {
	editorialActorLocker
	FindPostDelete(ctx context.Context, actor, commandID identifier.ID) (PostDeleteReceipt, [32]byte, bool, error)
	AcceptPostDelete(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostDelete, fingerprint [32]byte,
	) (PostDeleteReceipt, error)
}

// PostDeleteStore owns completion of the deletion transaction.
type PostDeleteStore interface {
	TransactPostDelete(ctx context.Context, work func(PostDeleteTransaction) error) error
}

// PostDeleteService authorizes the delete and releases the receipt after commit.
type PostDeleteService struct {
	flow editorialCommandFlow[content.PostDelete, PostDeleteReceipt, PostDeleteTransaction]
}

// NewPostDeleteService binds the deletion transaction port.
func NewPostDeleteService(store PostDeleteStore) (*PostDeleteService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	return &PostDeleteService{
		flow: editorialCommandFlow[content.PostDelete, PostDeleteReceipt, PostDeleteTransaction]{
			transact: store.TransactPostDelete,
			find:     PostDeleteTransaction.FindPostDelete,
			accept:   PostDeleteTransaction.AcceptPostDelete,
		},
	}, nil
}

// Apply returns the recorded outcome for a new command or its exact replay.
func (service *PostDeleteService) Apply(
	ctx context.Context, authorization Authorization, command content.PostDelete,
) (PostDeleteReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostDeleteReceipt{}, ErrPostDeleteUnavailable
	}

	var receipt PostDeleteReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostDelete, &receipt)
	if err != nil {
		return PostDeleteReceipt{}, localCommandFailure(
			err, ErrPostDeleteUnavailable, content.ErrPostDelete, ErrPostDraftNotFound, ErrPostDraftStale,
			ErrPostDeleteReferenced, ErrUnauthenticated, ErrForbidden, ErrCommandConflict,
		)
	}

	return receipt, nil
}
