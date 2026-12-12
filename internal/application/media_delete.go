package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var (
	// ErrInvalidMediaDelete rejects malformed media and command identifiers.
	ErrInvalidMediaDelete = errors.New("invalid media deletion")
	// ErrMediaDeleteNotFound rejects deletion of missing or previously deleted media.
	ErrMediaDeleteNotFound = errors.New("live media not found")
	// ErrMediaDeleteReferenced rejects deletion of a retained media reference.
	ErrMediaDeleteReferenced = errors.New("media has retained references")
	// ErrMediaDeleteUnavailable redacts persistence and commit failures.
	ErrMediaDeleteUnavailable = errors.New("media deletion unavailable")
)

// MediaDeleteReceipt is the original committed retirement of one media identity.
type MediaDeleteReceipt struct {
	MediaID   identifier.ID
	DeletedAt time.Time
	RequestID string
}

// MediaDeleteTransaction keeps local actor authority locked until commit.
type MediaDeleteTransaction interface {
	editorialActorLocker
	SubmitMediaDelete(
		ctx context.Context, actor, command, medium identifier.ID, audit AuditContext,
	) (MediaDeleteReceipt, error)
}

// MediaDeleteStore owns commit before a receipt can escape the service.
type MediaDeleteStore interface {
	TransactMediaDelete(ctx context.Context, work func(MediaDeleteTransaction) error) error
}

// MediaDeleteService retires an unreferenced media identity.
type MediaDeleteService struct{ store MediaDeleteStore }

// NewMediaDeleteService binds the commit-owning storage port.
func NewMediaDeleteService(store MediaDeleteStore) (*MediaDeleteService, error) {
	if store == nil {
		return nil, ErrMediaDeleteUnavailable
	}

	return &MediaDeleteService{store: store}, nil
}

// Delete rechecks authority even when replaying a previously accepted command.
func (service *MediaDeleteService) Delete(
	ctx context.Context, authorization Authorization, command, medium identifier.ID,
) (MediaDeleteReceipt, error) {
	if service == nil || service.store == nil {
		return MediaDeleteReceipt{}, ErrMediaDeleteUnavailable
	}

	if !command.Valid() || !medium.IsV7() {
		return MediaDeleteReceipt{}, ErrInvalidMediaDelete
	}

	principal, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MediaDeleteReceipt{}, mediaDeleteFailure(err)
	}

	if principal.RequestID() == "" || len(principal.RequestID()) > maximumAuditRequestIDBytes {
		return MediaDeleteReceipt{}, ErrMediaDeleteUnavailable
	}

	var receipt MediaDeleteReceipt

	err = service.store.TransactMediaDelete(ctx, func(transaction MediaDeleteTransaction) error {
		actor, lockErr := lockCommandActor(ctx, transaction, principal.ID(), identity.ManageMedia)
		if lockErr != nil {
			return lockErr
		}

		receipt, lockErr = acceptMediaDelete(ctx, transaction, actor, command, medium, principal.audit)

		return lockErr
	})
	if err != nil {
		return MediaDeleteReceipt{}, mediaDeleteFailure(err)
	}

	return receipt, nil
}

func acceptMediaDelete(
	ctx context.Context, transaction MediaDeleteTransaction, actor, command, medium identifier.ID, audit AuditContext,
) (MediaDeleteReceipt, error) {
	receipt, err := transaction.SubmitMediaDelete(ctx, actor, command, medium, audit)
	if err != nil {
		return MediaDeleteReceipt{}, fmt.Errorf("submit media deletion: %w", err)
	}

	if receipt.MediaID != medium {
		return MediaDeleteReceipt{}, ErrCommandConflict
	}

	if receipt.DeletedAt.IsZero() || receipt.RequestID == "" {
		return MediaDeleteReceipt{}, ErrMediaDeleteUnavailable
	}

	return receipt, nil
}

func mediaDeleteFailure(cause error) error {
	return localCommandFailure(fmt.Errorf("delete media: %w", cause), ErrMediaDeleteUnavailable,
		ErrUnauthenticated, ErrForbidden, ErrMediaDeleteNotFound, ErrMediaDeleteReferenced, ErrCommandConflict)
}
