package application

import (
	"context"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostRestoreUnavailable identifies an internal restore or commit failure.
var ErrPostRestoreUnavailable = errors.New("post restore unavailable")

// ErrPostRestoreSourceUnavailable identifies a missing source in the requested scope.
var ErrPostRestoreSourceUnavailable = errors.New("post restore source unavailable")

// PostRestoreReceipt identifies the accepted draft and the source that was copied.
type PostRestoreReceipt struct {
	PostID           identifier.ID
	Locale           locale.Code
	SourceRevisionID identifier.ID
	Head             MetadataHead
}

func (receipt PostRestoreReceipt) matches(command content.PostRestore) bool {
	target := command.Target()
	revision := receipt.Head.RevisionID

	return receipt.PostID == target.PostID && receipt.Locale == target.Locale &&
		receipt.SourceRevisionID == target.SourceRevisionID && revision.IsV7() &&
		revision != target.ExpectedRevisionID && revision != target.SourceRevisionID &&
		receipt.Head.Version > 1
}

// PostRestoreTransaction holds current actor authority and persists one restore.
type PostRestoreTransaction interface {
	editorialActorLocker
	FindPostRestore(
		ctx context.Context, actor, commandID identifier.ID,
	) (PostRestoreReceipt, [32]byte, bool, error)
	// AcceptPostRestore writes the new draft, audit and receipt in the same transaction.
	AcceptPostRestore(
		ctx context.Context, actor identifier.ID, audit AuditContext, command content.PostRestore, fingerprint [32]byte,
	) (PostRestoreReceipt, error)
}

// PostRestoreStore owns completion of a restore transaction.
type PostRestoreStore interface {
	TransactPostRestore(ctx context.Context, work func(PostRestoreTransaction) error) error
}

// PostRestoreService enforces editorial authority and stable restore outcomes.
type PostRestoreService struct {
	flow editorialCommandFlow[content.PostRestore, PostRestoreReceipt, PostRestoreTransaction]
}

// NewPostRestoreService binds the restore transaction port.
func NewPostRestoreService(store PostRestoreStore) (*PostRestoreService, error) {
	if store == nil {
		return nil, errEditorialCommandConfiguration
	}

	flow := editorialCommandFlow[content.PostRestore, PostRestoreReceipt, PostRestoreTransaction]{
		transact: store.TransactPostRestore,
		find:     PostRestoreTransaction.FindPostRestore,
		accept:   PostRestoreTransaction.AcceptPostRestore,
	}

	return &PostRestoreService{flow: flow}, nil
}

// Apply returns the accepted or replayed outcome after commit.
func (service *PostRestoreService) Apply(
	ctx context.Context, authorization Authorization, command content.PostRestore,
) (PostRestoreReceipt, error) {
	if service == nil || service.flow.transact == nil {
		return PostRestoreReceipt{}, ErrPostRestoreUnavailable
	}

	var receipt PostRestoreReceipt

	err := service.flow.apply(ctx, authorization, command, content.ErrPostRestore, &receipt)
	if err != nil {
		return PostRestoreReceipt{}, localCommandFailure(err, ErrPostRestoreUnavailable, content.ErrPostRestore,
			ErrPostDraftNotFound, ErrPostDraftStale, ErrPostRestoreSourceUnavailable, ErrPostDraftSlugTaken,
			ErrUnauthenticated, ErrForbidden, ErrCommandConflict)
	}

	return receipt, nil
}
