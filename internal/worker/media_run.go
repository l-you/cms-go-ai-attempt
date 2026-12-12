package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/raster"
	"github.com/RevoTale/cms-go/internal/adapters/s3"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/core/jobs"
	"github.com/RevoTale/cms-go/internal/core/media"
	"github.com/RevoTale/cms-go/internal/telemetry"
)

// RunMedia serves verification jobs using private database and object storage authority.
func RunMedia(ctx context.Context, configuration config.Worker, logger *slog.Logger) error {
	if logger == nil {
		return errWorkerLogger
	}

	storage := configuration.MediaStorage
	credentials := s3.StaticUploadCredentials(storage.AccessKey.Value(), storage.SecretKey.Value())

	source, err := s3.NewUploadObjectReader(storage.Endpoint, storage.Bucket, storage.Region, credentials)
	if err != nil {
		return fmt.Errorf("compose verification source: %w", err)
	}

	blobs, err := s3.NewBlobWriter(storage.Endpoint, configuration.MediaBlobBucket, storage.Region, credentials)
	if err != nil {
		return fmt.Errorf("compose verification destination: %w", err)
	}

	run := func(execution, heartbeat *postgres.WorkerConnection) error {
		executor := mediaJobExecutor{
			store: postgres.NewMediaJobStore(execution.Conn()), completion: postgres.NewJobLeaseManager(execution.Conn()),
			source: source, blobs: blobs,
		}

		return runMediaPoller(ctx, configuration, &executor, postgres.NewMediaJobStore(heartbeat.Conn()), logger)
	}

	return withWorkerConnections(ctx, configuration, mediaWorkerReady, run)
}

func mediaWorkerReady(ctx context.Context, connection *postgres.WorkerConnection) error {
	err := postgres.NewMediaWorkerReadiness(connection.Conn()).Ready(ctx)
	if err != nil {
		return fmt.Errorf("verify media worker role: %w", err)
	}

	return nil
}

func runMediaPoller(
	ctx context.Context, configuration config.Worker, executor *mediaJobExecutor,
	heartbeat *postgres.MediaJobStore, logger *slog.Logger,
) error {
	runner, err := application.NewLeaseRunner(executor, heartbeat, configuration.Grant)
	if err != nil {
		return fmt.Errorf("compose media lease supervision: %w", err)
	}

	var failures telemetry.JobFailures

	poller, err := application.NewLocalJobPoller(application.LocalJobPollerOptions{
		Kind: jobs.VerifyMediaUpload, Claimer: executor.store, Runner: runner, Reporter: &failures,
		Grant: configuration.Grant, IdleWait: configuration.IdleWait, ErrorWait: configuration.ErrorWait,
		StorageTimeout: configuration.StorageTimeout, ClaimTimeout: configuration.ClaimTimeout,
	})
	if err != nil {
		return fmt.Errorf("compose media polling: %w", err)
	}

	return runReadyPoller(ctx, poller, &failures, logger)
}

type mediaJobExecutor struct {
	store      *postgres.MediaJobStore
	completion *postgres.JobLeaseManager
	source     *s3.UploadObjectReader
	blobs      *s3.BlobWriter
}

func (executor *mediaJobExecutor) Execute(ctx context.Context, lease jobs.Lease) error {
	upload, observed, err := executor.store.ReadWork(ctx, lease)
	if err != nil {
		return fmt.Errorf("load accepted media work: %w", err)
	}

	verified, err := StoreVerifiedUpload(ctx, executor.source, executor.blobs, upload, observed)
	if err != nil {
		if ctx.Err() != nil || !isPermanentMediaFailure(err) {
			return err
		}

		return executor.fail(ctx, lease)
	}

	return executor.complete(ctx, lease, verified)
}

func (executor *mediaJobExecutor) complete(ctx context.Context, lease jobs.Lease, verified VerifiedUpload) error {
	width, height := verified.Dimensions.X, verified.Dimensions.Y
	if width < 1 || width > math.MaxInt32 || height < 1 || height > math.MaxInt32 {
		return raster.ErrRasterDimensions
	}

	_, err := executor.completion.CompleteMediaVerification(ctx, lease,
		verified.Blob.SHA256(), int32(width), int32(height))
	if err != nil {
		return fmt.Errorf("register verified media: %w", err)
	}

	return nil
}

func (executor *mediaJobExecutor) fail(ctx context.Context, lease jobs.Lease) error {
	settled, err := executor.store.Fail(ctx, lease)
	if err != nil {
		return fmt.Errorf("settle rejected media: %w", err)
	}

	if !settled {
		return application.ErrJobOwnershipLost
	}

	return nil
}

func isPermanentMediaFailure(cause error) bool {
	for _, rejection := range [...]error{
		application.ErrMediaUploadObjectMissing, application.ErrMediaUploadObjectMismatch,
		media.ErrPayloadLength, media.ErrPayloadChecksum, raster.ErrRasterUnsupported,
		raster.ErrRasterInvalid, raster.ErrRasterDimensions, s3.ErrBlobStorageMismatch,
	} {
		if errors.Is(cause, rejection) {
			return true
		}
	}

	return false
}
