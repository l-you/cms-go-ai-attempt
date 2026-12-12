package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type sharedDraftPort struct {
	linkRestorePort

	saved application.PostSharedDraftReceipt
}

func (port *sharedDraftPort) TransactPostSharedDraft(
	_ context.Context, work func(application.PostSharedDraftTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *sharedDraftPort) FindPostSharedDraft(
	_ context.Context, _, _ identifier.ID,
) (application.PostSharedDraftReceipt, [32]byte, bool, error) {
	port.reads++

	return port.saved, port.hash, port.replay, nil
}

func (port *sharedDraftPort) AcceptPostSharedDraft(
	_ context.Context, _ identifier.ID, _ application.AuditContext, _ content.PostSharedDraft, _ [32]byte,
) (application.PostSharedDraftReceipt, error) {
	port.writes++

	return port.saved, nil
}

func TestPostSharedDraftAuthorizationAndReplay(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	base, restore := newLinkRestorePort(t, auth)
	target := restore.Target()

	var input content.PostSharedDraftInput

	input.PostID, input.ExpectedRevisionID = target.LinkID, target.ExpectedRevisionID
	input.AuthorIDs = []identifier.ID{target.LinkID}
	command, err := content.NewPostSharedDraft(restore.CommandID(), input)
	require.NoError(t, err)

	var port sharedDraftPort

	port.linkRestorePort = *base
	port.saved = application.PostSharedDraftReceipt{PostID: input.PostID, Head: base.result.State.Head}
	port.hash, err = command.Fingerprint()
	require.NoError(t, err)

	service, err := application.NewPostSharedDraftService(&port)
	require.NoError(t, err)

	scope := fixtureScope(ctx, t, auth)
	port.commitError = errPrivateLinkCreation
	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostSharedDraftUnavailable)
	require.Zero(t, receipt)

	port.commitError, port.replay = nil, true
	receipt, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, port.saved, receipt)
	require.Equal(t, 1, port.writes)

	port.found = false
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Equal(t, 2, port.reads)
}
