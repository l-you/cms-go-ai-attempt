package application

import (
	"context"
	"errors"
	"time"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostUnpublishUnavailable identifies an internal withdrawal or commit failure.
var ErrPostUnpublishUnavailable = errors.New("post unpublication unavailable")

// PostUnpublishReceipt identifies the immutable result of the withdrawal command.
type PostUnpublishReceipt struct {
	PostID           identifier.ID
	SharedRevisionID identifier.ID
	LocaleRevisionID identifier.ID
	Locale           locale.Code
	FirstPublishedAt time.Time
}

func (receipt PostUnpublishReceipt) matches(command content.PostUnpublish) bool {
	target := command.Target()

	return receipt.PostID == target.PostID && receipt.Locale == target.Locale &&
		receipt.LocaleRevisionID == target.LocaleRevisionID && receipt.SharedRevisionID == target.SharedRevisionID &&
		!receipt.FirstPublishedAt.IsZero()
}

// PostUnpublishTransaction holds editorial authority and persists one withdrawal.
type PostUnpublishTransaction interface {
	editorialActorLocker
	FindPostUnpublish(ctx context.Context, actor, commandID identifier.ID) (PostUnpublishReceipt, [32]byte, bool, error)
	// AcceptPostUnpublish writes pointers, routes, projections, audit and receipt in the same transaction.
	AcceptPostUnpublish(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostUnpublish, fingerprint [32]byte,
	) (PostUnpublishReceipt, error)
}

// PostUnpublishStore controls completion of withdrawal transactions.
type PostUnpublishStore interface {
	TransactPostUnpublish(ctx context.Context, work func(PostUnpublishTransaction) error) error
}

// PostUnpublishService enforces editorial authority and stable results.
type PostUnpublishService struct {
	flow editorialCommandFlow[content.PostUnpublish, PostUnpublishReceipt, PostUnpublishTransaction]
}

// NewPostUnpublishService binds the withdrawal transaction port.
func NewPostUnpublishService(store PostUnpublishStore) (*PostUnpublishService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	flow := editorialCommandFlow[content.PostUnpublish, PostUnpublishReceipt, PostUnpublishTransaction]{
		transact: store.TransactPostUnpublish,
		find:     PostUnpublishTransaction.FindPostUnpublish,
		accept:   PostUnpublishTransaction.AcceptPostUnpublish,
	}

	return &PostUnpublishService{flow: flow}, nil
}

// Apply returns the accepted or replayed result after commit.
func (service *PostUnpublishService) Apply(
	ctx context.Context, authorization Authorization, command content.PostUnpublish,
) (PostUnpublishReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostUnpublishReceipt{}, ErrPostUnpublishUnavailable
	}

	var receipt PostUnpublishReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostUnpublish, &receipt)
	if err != nil {
		return PostUnpublishReceipt{}, localCommandFailure(err, ErrPostUnpublishUnavailable, content.ErrPostUnpublish,
			ErrPostDraftNotFound, ErrPostDraftStale,
			ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
	}

	return receipt, nil
}
