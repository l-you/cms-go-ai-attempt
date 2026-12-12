package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/media"
)

var (
	// ErrInvalidMediaUploadIntent rejects an unconstructed declaration or invalid command UUID.
	ErrInvalidMediaUploadIntent = errors.New("invalid media upload intent")
	// ErrMediaUploadIntentUnavailable redacts transaction and storage failures.
	ErrMediaUploadIntentUnavailable = errors.New("media upload intent unavailable")
)

// MediaUploadIntent is the committed identity and lifetime of one temporary object.
type MediaUploadIntent struct {
	ID           identifier.ID
	TemporaryKey string
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

// MediaUploadIntentTransaction stores exactly one immutable declaration per actor and command.
type MediaUploadIntentTransaction interface {
	editorialActorLocker
	InsertMediaUploadIntent(
		ctx context.Context, actor, command identifier.ID, metadata media.UploadMetadata, fingerprint [32]byte,
	) (MediaUploadIntent, bool, error)
	ReadMediaUploadIntent(ctx context.Context, actor, command identifier.ID) (MediaUploadIntent, [32]byte, error)
}

// MediaUploadIntentStore returns successful effects only after transaction commit.
type MediaUploadIntentStore interface {
	TransactMediaUploadIntent(ctx context.Context, work func(MediaUploadIntentTransaction) error) error
}

// MediaUploadIntentService authorizes and durably records direct-upload declarations.
type MediaUploadIntentService struct{ store MediaUploadIntentStore }

// NewMediaUploadIntentService binds the transactional declaration store.
func NewMediaUploadIntentService(store MediaUploadIntentStore) (*MediaUploadIntentService, error) {
	if store == nil {
		return nil, ErrMediaUploadIntentUnavailable
	}

	return &MediaUploadIntentService{store: store}, nil
}

// Create returns the original intent on an exact retry, including its unchanged expiry.
func (service *MediaUploadIntentService) Create(
	ctx context.Context, authorization Authorization, command identifier.ID, metadata media.UploadMetadata,
) (MediaUploadIntent, error) {
	if service == nil || service.store == nil {
		return MediaUploadIntent{}, ErrMediaUploadIntentUnavailable
	}

	if !command.Valid() || !metadata.Valid() {
		return MediaUploadIntent{}, ErrInvalidMediaUploadIntent
	}

	principal, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MediaUploadIntent{}, mediaUploadIntentFailure(err)
	}

	var result MediaUploadIntent

	err = service.store.TransactMediaUploadIntent(ctx, func(transaction MediaUploadIntentTransaction) error {
		actor, lockErr := lockCommandActor(ctx, transaction, principal.ID(), identity.ManageMedia)
		if lockErr != nil {
			return lockErr
		}

		result, lockErr = persistMediaUploadIntent(ctx, transaction, actor, command, metadata)

		return lockErr
	})
	if err != nil {
		return MediaUploadIntent{}, mediaUploadIntentFailure(err)
	}

	return result, nil
}

func requireMediaAuthority(ctx context.Context, authorization Authorization) (Principal, error) {
	if authorization == nil || localCommandContext(ctx) != nil {
		return Principal{}, ErrMediaUploadIntentUnavailable
	}

	principal, err := authorization.Require(ctx, identity.ManageMedia)
	if err != nil {
		return Principal{}, fmt.Errorf("authorize media operation: %w", err)
	}

	if !principal.ID().IsV7() || !principal.Role().Allows(identity.ManageMedia) {
		return Principal{}, ErrForbidden
	}

	return principal, nil
}

func persistMediaUploadIntent(
	ctx context.Context, transaction MediaUploadIntentTransaction,
	actor, command identifier.ID, metadata media.UploadMetadata,
) (MediaUploadIntent, error) {
	fingerprint := metadata.Fingerprint()

	result, inserted, err := transaction.InsertMediaUploadIntent(ctx, actor, command, metadata, fingerprint)
	if err != nil {
		return MediaUploadIntent{}, fmt.Errorf("persist upload intent: %w", err)
	}

	if inserted {
		return result, nil
	}

	result, observed, err := transaction.ReadMediaUploadIntent(ctx, actor, command)
	if err != nil {
		return MediaUploadIntent{}, fmt.Errorf("replay upload intent: %w", err)
	}

	if fingerprint != observed {
		return MediaUploadIntent{}, ErrCommandConflict
	}

	return result, nil
}

func mediaUploadIntentFailure(cause error) error {
	return localCommandFailure(cause, ErrMediaUploadIntentUnavailable,
		ErrUnauthenticated, ErrForbidden, ErrCommandConflict, ErrInvalidMediaUploadIntent)
}
