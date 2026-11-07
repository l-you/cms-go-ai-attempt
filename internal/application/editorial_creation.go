package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errEditorialReceipt = errors.New("invalid editorial creation receipt")

type editorialCreationRequest interface {
	CommandID() identifier.ID
	Fingerprint() ([32]byte, error)
}

type editorialCreationReceipt interface {
	valid() bool
}

type editorialCreationFlow[C editorialCreationRequest, R editorialCreationReceipt, T editorialActorLocker] struct {
	transact func(context.Context, func(T) error) error
	find     func(T, context.Context, identifier.ID, identifier.ID) (R, [32]byte, bool, error)
	accept   func(T, context.Context, identifier.ID, AuditContext, C, [32]byte) (R, error)
}

func (flow editorialCreationFlow[C, R, T]) create(
	ctx context.Context, authorization Authorization, request C, invalid error, result *R,
) error {
	principal, fingerprint, err := prepareEditorialCommand(ctx, authorization, request.Fingerprint, invalid)
	if err != nil {
		return err
	}

	var accepted R

	err = flow.transact(ctx, func(transaction T) error {
		return flow.acceptCommand(ctx, transaction, principal, request, fingerprint, &accepted)
	})
	if err != nil {
		return err
	}

	if !accepted.valid() {
		return errEditorialReceipt
	}

	*result = accepted

	return nil
}

func (flow editorialCreationFlow[C, R, T]) acceptCommand(
	ctx context.Context, transaction T, principal Principal, request C, fingerprint [32]byte, accepted *R,
) error {
	actor, err := lockEditorialActor(ctx, transaction, principal.ID())
	if err != nil {
		return err
	}

	receipt, acceptedHash, replay, err := flow.find(transaction, ctx, actor, request.CommandID())
	if err != nil {
		return fmt.Errorf("read editorial creation receipt: %w", err)
	}

	if replay {
		if acceptedHash != fingerprint {
			return ErrCommandConflict
		}
	} else {
		audit := AuditContext{RequestID: principal.RequestID()}

		receipt, err = flow.accept(transaction, ctx, actor, audit, request, fingerprint)
		if err != nil {
			return fmt.Errorf("accept editorial creation: %w", err)
		}
	}

	err = localCommandContext(ctx)
	if err != nil {
		return err
	}

	if !receipt.valid() {
		return errEditorialReceipt
	}

	*accepted = receipt

	return nil
}
