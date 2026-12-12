package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var (
	// ErrMediaUploadNotFound identifies an absent actor-scoped intent.
	ErrMediaUploadNotFound = errors.New("media upload intent not found")
	// ErrMediaUploadObjectMissing means storage has no current object for the intent.
	ErrMediaUploadObjectMissing = errors.New("media upload object missing")
	// ErrMediaUploadObjectMismatch identifies inconsistent storage metadata.
	ErrMediaUploadObjectMismatch = errors.New("media upload object does not match the declaration")
	// ErrMediaUploadFinalizeUnavailable redacts store and storage failures.
	ErrMediaUploadFinalizeUnavailable = errors.New("media upload finalization unavailable")
)

// MediaUploadObservation carries metadata only, including identity for conditional verification.
type MediaUploadObservation struct {
	ByteLength  int64
	ContentType string
	Checksum    [sha256.Size]byte
	HasChecksum bool
	ETag        string
	Version     string
}

// MediaUploadFinalizationState combines the declaration and any committed verification job.
type MediaUploadFinalizationState struct {
	UploadID    identifier.ID
	JobID       identifier.ID
	Expired     bool
	ByteLength  int64
	ContentType string
	Checksum    [sha256.Size]byte
	HasChecksum bool
}

func (state MediaUploadFinalizationState) matches(observed MediaUploadObservation) bool {
	return state.ByteLength == observed.ByteLength && state.ContentType == observed.ContentType &&
		(!state.HasChecksum || (observed.HasChecksum && state.Checksum == observed.Checksum))
}

// MediaUploadFinalizationReceipt identifies the accepted job without exposing storage metadata.
type MediaUploadFinalizationReceipt struct {
	UploadID identifier.ID
	JobID    identifier.ID
}

// MediaUploadHeadReader observes the server-owned temporary key for an upload UUID.
type MediaUploadHeadReader interface {
	ReadMediaUploadHead(ctx context.Context, upload identifier.ID) (MediaUploadObservation, error)
}

// MediaUploadFinalizationTransaction handles the scoped read and atomic acceptance.
type MediaUploadFinalizationTransaction interface {
	editorialActorLocker
	ReadMediaUploadFinalization(ctx context.Context, actor, command identifier.ID) (MediaUploadFinalizationState, error)
	AcceptMediaUploadFinalization(
		ctx context.Context, upload, actor, command identifier.ID, observed MediaUploadObservation,
	) (identifier.ID, error)
}

// MediaUploadFinalizationStore owns short transactions and returns success only after commit.
type MediaUploadFinalizationStore interface {
	TransactMediaUploadFinalization(ctx context.Context, work func(MediaUploadFinalizationTransaction) error) error
}

// MediaUploadFinalizeService prepares verification jobs from HEAD metadata.
type MediaUploadFinalizeService struct {
	store MediaUploadFinalizationStore
	head  MediaUploadHeadReader
}

// NewMediaUploadFinalizeService binds the persistence and metadata adapters.
func NewMediaUploadFinalizeService(
	store MediaUploadFinalizationStore, head MediaUploadHeadReader,
) (*MediaUploadFinalizeService, error) {
	if store == nil || head == nil {
		return nil, ErrMediaUploadFinalizeUnavailable
	}

	return &MediaUploadFinalizeService{store: store, head: head}, nil
}

// Finalize checks replay before accessing storage and fences acceptance after HEAD.
func (service *MediaUploadFinalizeService) Finalize(
	ctx context.Context, authorization Authorization, command identifier.ID,
) (MediaUploadFinalizationReceipt, error) {
	if service == nil || service.store == nil || service.head == nil {
		return MediaUploadFinalizationReceipt{}, ErrMediaUploadFinalizeUnavailable
	}

	if !command.Valid() {
		return MediaUploadFinalizationReceipt{}, ErrInvalidMediaUploadIntent
	}

	principal, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MediaUploadFinalizationReceipt{}, mediaFinalizationFailure(err)
	}

	receipt, err := service.finalizeAuthorized(ctx, principal.ID(), command)
	if err != nil {
		return MediaUploadFinalizationReceipt{}, mediaFinalizationFailure(err)
	}

	return receipt, nil
}

func (service *MediaUploadFinalizeService) finalizeAuthorized(
	ctx context.Context, actor, command identifier.ID,
) (MediaUploadFinalizationReceipt, error) {
	state, err := service.readState(ctx, actor, command)
	if err != nil {
		return MediaUploadFinalizationReceipt{}, err
	}

	if state.JobID.IsV7() {
		return MediaUploadFinalizationReceipt{UploadID: state.UploadID, JobID: state.JobID}, nil
	}

	if state.Expired {
		return MediaUploadFinalizationReceipt{}, ErrMediaUploadExpired
	}

	observed, err := service.head.ReadMediaUploadHead(ctx, state.UploadID)
	if err != nil {
		return MediaUploadFinalizationReceipt{}, fmt.Errorf("observe media upload: %w", err)
	}

	if !state.matches(observed) {
		return MediaUploadFinalizationReceipt{}, ErrMediaUploadObjectMismatch
	}

	return service.accept(ctx, actor, command, observed)
}

func (service *MediaUploadFinalizeService) readState(
	ctx context.Context, actor, command identifier.ID,
) (MediaUploadFinalizationState, error) {
	var state MediaUploadFinalizationState

	err := service.store.TransactMediaUploadFinalization(ctx, func(transaction MediaUploadFinalizationTransaction) error {
		_, err := lockCommandActor(ctx, transaction, actor, identity.ManageMedia)
		if err != nil {
			return err
		}

		state, err = transaction.ReadMediaUploadFinalization(ctx, actor, command)
		if err != nil {
			return fmt.Errorf("read media finalization state: %w", err)
		}

		return nil
	})
	if err != nil {
		return MediaUploadFinalizationState{}, fmt.Errorf("read upload transaction: %w", err)
	}

	return state, nil
}

func mediaFinalizationFailure(cause error) error {
	return localCommandFailure(cause, ErrMediaUploadFinalizeUnavailable, ErrUnauthenticated, ErrForbidden,
		ErrMediaUploadNotFound, ErrMediaUploadExpired, ErrMediaUploadObjectMissing, ErrMediaUploadObjectMismatch)
}
