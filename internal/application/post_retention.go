package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const maxPostRetentionBatch = 100

var errPostRetentionExecution = errors.New("invalid post retention execution")

// PostRetentionBatch commits a leased batch and settles the job when it removes nothing.
type PostRetentionBatch interface {
	PruneBatch(ctx context.Context, lease jobs.Lease) (int32, error)
}

// PostRetentionExecutor drains bounded batches under one supervised claim.
type PostRetentionExecutor struct{ batch PostRetentionBatch }

// NewPostRetentionExecutor binds the transactional retention port.
func NewPostRetentionExecutor(batch PostRetentionBatch) (*PostRetentionExecutor, error) {
	if batch == nil {
		return nil, errPostRetentionExecution
	}

	return &PostRetentionExecutor{batch: batch}, nil
}

// Execute returns success after the database commits an empty batch and closes the attempt.
func (executor *PostRetentionExecutor) Execute(ctx context.Context, lease jobs.Lease) error {
	_, err := jobs.NewLease(lease.Snapshot())
	if err != nil || lease.Snapshot().Kind != jobs.PrunePostAutosaves || executor == nil || executor.batch == nil {
		return errPostRetentionExecution
	}

	for ctx.Err() == nil {
		removed, err := executor.batch.PruneBatch(ctx, lease)
		if err != nil {
			return jobRunFailure(err)
		}

		if removed < 0 || removed > maxPostRetentionBatch {
			return errPostRetentionExecution
		}

		if removed == 0 {
			return nil
		}
	}

	return jobRunFailure(ctx.Err())
}
