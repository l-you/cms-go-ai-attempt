package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func (service *MediaUploadFinalizeService) accept(
	ctx context.Context, actor, command identifier.ID, observed MediaUploadObservation,
) (MediaUploadFinalizationReceipt, error) {
	var receipt MediaUploadFinalizationReceipt

	err := service.store.TransactMediaUploadFinalization(ctx, func(transaction MediaUploadFinalizationTransaction) error {
		_, err := lockCommandActor(ctx, transaction, actor, identity.ManageMedia)
		if err != nil {
			return err
		}

		state, err := transaction.ReadMediaUploadFinalization(ctx, actor, command)
		if err != nil {
			return fmt.Errorf("lock media finalization declaration: %w", err)
		}

		job, err := acceptMediaObservation(ctx, transaction, state, actor, command, observed)
		if err != nil {
			return err
		}

		receipt = MediaUploadFinalizationReceipt{UploadID: state.UploadID, JobID: job}

		return nil
	})
	if err != nil {
		return MediaUploadFinalizationReceipt{}, fmt.Errorf("commit upload finalization: %w", err)
	}

	return receipt, nil
}

func acceptMediaObservation(
	ctx context.Context, transaction MediaUploadFinalizationTransaction, state MediaUploadFinalizationState,
	actor, command identifier.ID, observed MediaUploadObservation,
) (identifier.ID, error) {
	if state.JobID.IsV7() {
		return state.JobID, nil
	}

	if state.Expired {
		return identifier.ID{}, ErrMediaUploadExpired
	}

	job, err := transaction.AcceptMediaUploadFinalization(ctx, state.UploadID, actor, command, observed)
	if err != nil {
		return identifier.ID{}, fmt.Errorf("accept upload observation: %w", err)
	}

	return job, nil
}
