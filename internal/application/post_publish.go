package application

import (
	"context"
	"errors"
	"time"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostPublishUnavailable identifies an internal publication or commit failure.
var ErrPostPublishUnavailable = errors.New("post publication unavailable")

// ErrPostPublishSharedRequired means there is no published shared revision to retain.
var ErrPostPublishSharedRequired = errors.New("publishing this locale requires a shared revision")

// ErrPostPublishExternalLinkUnavailable means a referenced external link is retired.
var ErrPostPublishExternalLinkUnavailable = errors.New("publication requires active external links")

// PostPublishReceipt identifies the immutable result of the publication command.
type PostPublishReceipt struct {
	PostID           identifier.ID
	SharedRevisionID identifier.ID
	LocaleRevisionID identifier.ID
	Locale           locale.Code
	FirstPublishedAt time.Time
}

func (receipt PostPublishReceipt) matches(command content.PostPublish) bool {
	target := command.Target()

	return receipt.PostID == target.PostID && receipt.Locale == target.Locale &&
		receipt.LocaleRevisionID == target.LocaleRevisionID && receipt.SharedRevisionID.IsV7() &&
		(target.Mode == content.PublishLocaleOnly || receipt.SharedRevisionID == target.SharedRevisionID) &&
		!receipt.FirstPublishedAt.IsZero()
}

// PostPublishTransaction holds editorial authority and persists one publication.
type PostPublishTransaction interface {
	editorialActorLocker
	FindPostPublish(ctx context.Context, actor, commandID identifier.ID) (PostPublishReceipt, [32]byte, bool, error)
	// AcceptPostPublish writes pointers, routes, projections, audit and receipt in the same transaction.
	AcceptPostPublish(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostPublish, fingerprint [32]byte,
	) (PostPublishReceipt, error)
}

// PostPublishStore controls completion of publication transactions.
type PostPublishStore interface {
	TransactPostPublish(ctx context.Context, work func(PostPublishTransaction) error) error
}

// PostPublishService enforces editorial authority and stable results.
type PostPublishService struct {
	flow editorialCommandFlow[content.PostPublish, PostPublishReceipt, PostPublishTransaction]
}

// NewPostPublishService binds the publication transaction port.
func NewPostPublishService(store PostPublishStore) (*PostPublishService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	flow := editorialCommandFlow[content.PostPublish, PostPublishReceipt, PostPublishTransaction]{
		transact: store.TransactPostPublish,
		find:     PostPublishTransaction.FindPostPublish,
		accept:   PostPublishTransaction.AcceptPostPublish,
	}

	return &PostPublishService{flow: flow}, nil
}

// Apply returns the accepted or replayed result after commit.
func (service *PostPublishService) Apply(
	ctx context.Context, authorization Authorization, command content.PostPublish,
) (PostPublishReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostPublishReceipt{}, ErrPostPublishUnavailable
	}

	var receipt PostPublishReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostPublish, &receipt)
	if err != nil {
		return PostPublishReceipt{}, localCommandFailure(err, ErrPostPublishUnavailable, content.ErrPostPublish,
			ErrPostDraftNotFound, ErrPostDraftStale, ErrPostPublishSharedRequired, ErrPostPublishExternalLinkUnavailable,
			ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
	}

	return receipt, nil
}
