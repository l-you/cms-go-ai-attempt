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
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type postDraftPort struct {
	linkRestorePort

	saved application.PostDraftReceipt
}

func (port *postDraftPort) TransactPostDraft(
	_ context.Context, work func(application.PostDraftTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *postDraftPort) FindPostDraft(
	_ context.Context, _, _ identifier.ID,
) (application.PostDraftReceipt, [32]byte, bool, error) {
	port.reads++

	return port.saved, port.hash, port.replay, nil
}

func (port *postDraftPort) AcceptPostDraft(
	_ context.Context, _ identifier.ID, _ application.AuditContext,
	_ content.PostDraftCommand, _ [32]byte, _ []content.Reference,
) (application.PostDraftReceipt, error) {
	port.writes++

	return port.saved, nil
}

func TestPostDraftAuthorizationReplayAndCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	base, restore := newLinkRestorePort(t, auth)
	command := postDraftFixture(t, restore)
	digest, err := command.Fingerprint()
	require.NoError(t, err)

	var port postDraftPort

	port.linkRestorePort = *base
	port.hash = digest
	port.saved = application.PostDraftReceipt{
		PostID: command.Input().PostID, Locale: locale.English, Head: base.result.State.Head,
	}
	port.saved.Head.Version = 2

	parses := 0
	service, err := application.NewPostDraftService(&port, func(string) ([]content.Reference, error) {
		parses++

		return nil, nil
	})
	require.NoError(t, err)

	scope := fixtureScope(ctx, t, auth)
	port.commitError = errPrivateLinkCreation
	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostDraftUnavailable)
	require.Zero(t, receipt)
	require.NotContains(t, err.Error(), errPrivateLinkCreation.Error())

	port.commitError = nil
	port.replay = true
	receipt, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, port.saved, receipt)
	require.Equal(t, 1, port.writes)
	require.Equal(t, 1, parses)

	port.hash = [32]byte{}
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	port.found = false
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Equal(t, 3, port.reads)
}

func postDraftFixture(t *testing.T, restore content.ExternalLinkRestore) content.PostDraftCommand {
	t.Helper()

	translation, err := content.NewPostTranslation(locale.English, "Draft", "Draft text")
	require.NoError(t, err)

	var input content.PostDraftInput

	input.PostID, input.ExpectedRevisionID = restore.Target().LinkID, restore.Target().ExpectedRevisionID
	input.Translation, input.Slug, input.SaveKind = translation, "draft", content.PostDraftManual

	command, err := content.NewPostDraftCommand(restore.CommandID(), input)
	require.NoError(t, err)

	return command
}
