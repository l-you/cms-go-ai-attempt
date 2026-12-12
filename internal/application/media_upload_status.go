package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

// MediaUploadPhase is the browser-visible lifecycle of an accepted upload.
type MediaUploadPhase int16

// Upload progress separates waiting for a PUT from asynchronous verification.
const (
	MediaWaitingForUpload MediaUploadPhase = 1
	MediaVerifying        MediaUploadPhase = 2
	MediaReady            MediaUploadPhase = 3
	MediaFailed           MediaUploadPhase = 4
	MediaExpired          MediaUploadPhase = 5
)

// ErrMediaUploadStatusUnavailable redacts storage and inconsistent state.
var ErrMediaUploadStatusUnavailable = errors.New("media upload status unavailable")

// MediaUploadStatus contains safe identifiers and lifecycle metadata for the uploader.
type MediaUploadStatus struct {
	UploadID  identifier.ID
	State     MediaUploadPhase
	ExpiresAt time.Time
	JobID     identifier.ID
	MediaID   identifier.ID
}

// MediaUploadProgress combines one consistent declaration/job/completion snapshot.
type MediaUploadProgress struct {
	Status    MediaUploadStatus
	JobState  jobs.State
	Expired   bool
	Finalized bool
}

// MediaUploadStatusStore reads only the given local actor's upload declaration.
type MediaUploadStatusStore interface {
	FindMediaUploadProgress(ctx context.Context, actor, upload identifier.ID) (MediaUploadProgress, bool, error)
}

// MediaUploadStatusService reports progress after fresh media authorization.
type MediaUploadStatusService struct{ store MediaUploadStatusStore }

// NewMediaUploadStatusService binds a read-only storage port.
func NewMediaUploadStatusService(store MediaUploadStatusStore) *MediaUploadStatusService {
	return &MediaUploadStatusService{store: store}
}

// Read hides other uploaders' declarations and returns safe progress for the current actor.
func (service *MediaUploadStatusService) Read(
	ctx context.Context, authorization Authorization, upload identifier.ID,
) (MediaUploadStatus, bool, error) {
	principal, err := requireMediaAuthority(ctx, authorization)
	if err != nil {
		return MediaUploadStatus{}, false, err
	}

	if service == nil || service.store == nil {
		return MediaUploadStatus{}, false, ErrMediaUploadStatusUnavailable
	}

	if !upload.IsV7() {
		var absent MediaUploadStatus

		return absent, false, nil
	}

	progress, found, err := service.store.FindMediaUploadProgress(ctx, principal.ID(), upload)
	if err != nil {
		return MediaUploadStatus{}, false, fmt.Errorf("read upload progress: %w", err)
	}

	if !found {
		var absent MediaUploadStatus

		return absent, false, nil
	}

	phase, err := mediaUploadPhase(progress)
	if err != nil {
		return MediaUploadStatus{}, false, err
	}

	progress.Status.State = phase

	return progress.Status, true, nil
}

func mediaUploadPhase(progress MediaUploadProgress) (MediaUploadPhase, error) {
	if progress.Finalized {
		if progress.Status.MediaID.IsV7() && progress.JobState == jobs.Succeeded {
			return MediaReady, nil
		}

		return 0, ErrMediaUploadStatusUnavailable
	}

	if !progress.Status.JobID.Valid() {
		if progress.Expired {
			return MediaExpired, nil
		}

		return MediaWaitingForUpload, nil
	}

	switch progress.JobState {
	case jobs.Queued, jobs.Running:
		return MediaVerifying, nil
	case jobs.Succeeded:
		return 0, ErrMediaUploadStatusUnavailable
	case jobs.Failed, jobs.Canceled, jobs.OutcomeUnknown:
		return MediaFailed, nil
	default:
		return 0, ErrMediaUploadStatusUnavailable
	}
}
