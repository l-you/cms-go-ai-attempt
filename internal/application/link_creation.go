package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var (
	// ErrInvalidExternalLinkCreation rejects unconstructed create commands.
	ErrInvalidExternalLinkCreation = errors.New("invalid external link creation")
	// ErrExternalLinkTargetTaken identifies a canonical target already owned by a link.
	ErrExternalLinkTargetTaken = errors.New("external link target already exists")
	// ErrExternalLinkCreationUnavailable redacts infrastructure and commit diagnostics.
	ErrExternalLinkCreationUnavailable = errors.New("external link creation unavailable")

	errExternalLinkCreationStore = errors.New("invalid external link creation store")
)

// ExternalLinkCreationReceipt identifies the immutable initial shared and locale revisions.
type ExternalLinkCreationReceipt struct {
	ExternalLinkID   identifier.ID
	GlobalRevisionID identifier.ID
	LocaleRevisionID identifier.ID
}

func (receipt ExternalLinkCreationReceipt) matches(_ content.ExternalLinkCreation) bool {
	return receipt.ExternalLinkID.IsV7() && receipt.GlobalRevisionID.IsV7() && receipt.LocaleRevisionID.IsV7()
}

// ExternalLinkCreationTransaction holds fresh actor authority and atomic local acceptance.
type ExternalLinkCreationTransaction interface {
	editorialActorLocker
	FindExternalLinkCreation(
		ctx context.Context, actor, commandID identifier.ID,
	) (ExternalLinkCreationReceipt, [32]byte, bool, error)
	// AcceptExternalLinkCreation persists heads, snapshots, receipt and redacted audit together.
	AcceptExternalLinkCreation(
		ctx context.Context, actor identifier.ID, audit AuditContext,
		request content.ExternalLinkCreation, fingerprint [32]byte,
	) (ExternalLinkCreationReceipt, error)
}

// ExternalLinkCreationStore owns transaction completion and commit failure reporting.
type ExternalLinkCreationStore interface {
	TransactExternalLinkCreation(ctx context.Context, work func(ExternalLinkCreationTransaction) error) error
}

// ExternalLinkCreationService applies the editorial command flow to exact link creation.
type ExternalLinkCreationService struct {
	flow editorialCommandFlow[content.ExternalLinkCreation, ExternalLinkCreationReceipt, ExternalLinkCreationTransaction]
}

// NewExternalLinkCreationService wires the immutable transaction flow once at composition.
func NewExternalLinkCreationService(store ExternalLinkCreationStore) (*ExternalLinkCreationService, error) {
	if store == nil {
		return nil, errExternalLinkCreationStore
	}

	return &ExternalLinkCreationService{flow: editorialCommandFlow[
		content.ExternalLinkCreation, ExternalLinkCreationReceipt, ExternalLinkCreationTransaction,
	]{
		transact: store.TransactExternalLinkCreation,
		find:     ExternalLinkCreationTransaction.FindExternalLinkCreation,
		accept:   ExternalLinkCreationTransaction.AcceptExternalLinkCreation,
	}}, nil
}

// Create rechecks current editorial authority before replay and returns only a committed receipt.
func (service *ExternalLinkCreationService) Create(
	ctx context.Context, authorization Authorization, request content.ExternalLinkCreation,
) (ExternalLinkCreationReceipt, error) {
	var receipt ExternalLinkCreationReceipt

	if service == nil || service.flow.transact == nil {
		return receipt, externalLinkCreationFailure(errExternalLinkCreationStore)
	}

	err := service.flow.apply(ctx, authorization, request, ErrInvalidExternalLinkCreation, &receipt)
	if err != nil {
		return ExternalLinkCreationReceipt{}, externalLinkCreationFailure(err)
	}

	return receipt, nil
}

func externalLinkCreationFailure(cause error) error {
	return localCommandFailure(cause, ErrExternalLinkCreationUnavailable, ErrInvalidExternalLinkCreation,
		ErrExternalLinkTargetTaken, ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
}
