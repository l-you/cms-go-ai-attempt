package application

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ErrPostWideUnpublishUnavailable identifies a whole-post withdrawal or commit failure.
var ErrPostWideUnpublishUnavailable = errors.New("whole-post withdrawal unavailable")

// PostWideUnpublishReceipt reports the exact committed publication that was withdrawn.
type PostWideUnpublishReceipt struct {
	PostID           identifier.ID
	SharedRevisionID identifier.ID
	FirstPublishedAt time.Time
	Locales          []content.PublishedLocaleHead
}

func (receipt PostWideUnpublishReceipt) matches(command content.PostWideUnpublish) bool {
	return receipt.PostID == command.PostID() && receipt.SharedRevisionID == command.SharedRevisionID() &&
		!receipt.FirstPublishedAt.IsZero() && slices.Equal(receipt.Locales, command.ObservedLocales())
}

// PostWideUnpublishTransaction holds editorial authority and persists one whole-post withdrawal.
type PostWideUnpublishTransaction interface {
	editorialActorLocker
	FindPostWideUnpublish(
		ctx context.Context, actor, commandID identifier.ID,
	) (PostWideUnpublishReceipt, [32]byte, bool, error)
	AcceptPostWideUnpublish(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostWideUnpublish, fingerprint [32]byte,
	) (PostWideUnpublishReceipt, error)
}

// PostWideUnpublishStore owns completion of the receipt transaction.
type PostWideUnpublishStore interface {
	TransactPostWideUnpublish(ctx context.Context, work func(PostWideUnpublishTransaction) error) error
}

// PostWideUnpublishService enforces active editorial authority and exact replay.
type PostWideUnpublishService struct {
	flow editorialCommandFlow[content.PostWideUnpublish, PostWideUnpublishReceipt, PostWideUnpublishTransaction]
}

// NewPostWideUnpublishService binds the transaction port.
func NewPostWideUnpublishService(store PostWideUnpublishStore) (*PostWideUnpublishService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	return &PostWideUnpublishService{
		flow: editorialCommandFlow[content.PostWideUnpublish, PostWideUnpublishReceipt, PostWideUnpublishTransaction]{
			transact: store.TransactPostWideUnpublish,
			find:     PostWideUnpublishTransaction.FindPostWideUnpublish,
			accept:   PostWideUnpublishTransaction.AcceptPostWideUnpublish,
		},
	}, nil
}

// Apply returns the original or newly accepted receipt only after commit.
func (service *PostWideUnpublishService) Apply(
	ctx context.Context, authorization Authorization, command content.PostWideUnpublish,
) (PostWideUnpublishReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostWideUnpublishReceipt{}, ErrPostWideUnpublishUnavailable
	}

	var receipt PostWideUnpublishReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostWideUnpublish, &receipt)
	if err != nil {
		return PostWideUnpublishReceipt{}, localCommandFailure(
			err, ErrPostWideUnpublishUnavailable, content.ErrPostWideUnpublish,
			ErrPostDraftNotFound, ErrPostDraftStale, ErrUnauthenticated, ErrForbidden, ErrCommandConflict,
		)
	}

	return receipt, nil
}
