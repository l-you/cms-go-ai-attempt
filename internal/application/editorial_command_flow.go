package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errEditorialReceipt = errors.New("invalid editorial command receipt")

type editorialCommandRequest interface {
	CommandID() identifier.ID
	Fingerprint() ([32]byte, error)
}

type editorialCommandReceipt[C editorialCommandRequest] interface {
	matches(command C) bool
}

type editorialCommandFlow[C editorialCommandRequest, R editorialCommandReceipt[C], T editorialActorLocker] struct {
	transact func(context.Context, func(T) error) error
	find     func(T, context.Context, identifier.ID, identifier.ID) (R, [32]byte, bool, error)
	accept   func(T, context.Context, identifier.ID, AuditContext, C, [32]byte) (R, error)
}

func (flow editorialCommandFlow[C, R, T]) apply(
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

	if !accepted.matches(request) {
		return errEditorialReceipt
	}

	*result = accepted

	return nil
}

func (flow editorialCommandFlow[C, R, T]) acceptCommand(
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

	if !receipt.matches(request) {
		return errEditorialReceipt
	}

	*accepted = receipt

	return nil
}
