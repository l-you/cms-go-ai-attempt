package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var (
	// ErrInvalidTagCreation identifies an unconstructed tag command.
	ErrInvalidTagCreation = errors.New("invalid tag creation")
	// ErrTagIdentifierTaken identifies a shared identifier already owned by a tag.
	ErrTagIdentifierTaken = errors.New("tag identifier already exists")
	// ErrTagCreationUnavailable redacts infrastructure and commit diagnostics.
	ErrTagCreationUnavailable = errors.New("tag creation unavailable")
	errTagCreationStore       = errors.New("invalid tag creation store")
)

// TagCreationReceipt identifies the immutable initial tag revisions.
type TagCreationReceipt struct {
	TagID            identifier.ID
	GlobalRevisionID identifier.ID
	LocaleRevisionID identifier.ID
}

func (receipt TagCreationReceipt) matches(_ content.TagCreation) bool {
	return receipt.TagID.IsV7() && receipt.GlobalRevisionID.IsV7() && receipt.LocaleRevisionID.IsV7()
}

// TagCreationTransaction holds the actor lock and atomic tag acceptance writes.
type TagCreationTransaction interface {
	editorialActorLocker
	FindTagCreation(ctx context.Context, actor, commandID identifier.ID) (TagCreationReceipt, [32]byte, bool, error)
	// AcceptTagCreation persists the tag, snapshots, receipt, audit and eligible projection.
	AcceptTagCreation(
		ctx context.Context, actor identifier.ID, audit AuditContext, request content.TagCreation, fingerprint [32]byte,
	) (TagCreationReceipt, error)
}

// TagCreationStore owns transaction commit and reports failures before acceptance.
type TagCreationStore interface {
	TransactTagCreation(ctx context.Context, work func(TagCreationTransaction) error) error
}

// TagCreationService authorizes tag creation and stable replay.
type TagCreationService struct{ store TagCreationStore }

// NewTagCreationService requires a transaction-owning storage port.
func NewTagCreationService(store TagCreationStore) (*TagCreationService, error) {
	if store == nil {
		return nil, errTagCreationStore
	}

	return &TagCreationService{store: store}, nil
}

// Create rechecks editorial authority inside the transaction and returns only a committed receipt.
func (service *TagCreationService) Create(
	ctx context.Context, authorization Authorization, request content.TagCreation,
) (TagCreationReceipt, error) {
	if service == nil || service.store == nil {
		return TagCreationReceipt{}, tagCreationFailure(errTagCreationStore)
	}

	flow := editorialCommandFlow[content.TagCreation, TagCreationReceipt, TagCreationTransaction]{
		transact: service.store.TransactTagCreation,
		find:     TagCreationTransaction.FindTagCreation,
		accept:   TagCreationTransaction.AcceptTagCreation,
	}

	var receipt TagCreationReceipt

	err := flow.apply(ctx, authorization, request, ErrInvalidTagCreation, &receipt)
	if err != nil {
		return TagCreationReceipt{}, tagCreationFailure(err)
	}

	return receipt, nil
}

func tagCreationFailure(cause error) error {
	return localCommandFailure(cause, ErrTagCreationUnavailable, ErrForbidden, ErrUnauthenticated,
		ErrCommandConflict, ErrInvalidTagCreation, ErrTagIdentifierTaken)
}
