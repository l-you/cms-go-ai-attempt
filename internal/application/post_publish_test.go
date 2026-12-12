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

type postPublishPort struct {
	linkRestorePort

	receipt application.PostPublishReceipt
}

func (port *postPublishPort) TransactPostPublish(
	_ context.Context, work func(application.PostPublishTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *postPublishPort) FindPostPublish(
	_ context.Context, _, _ identifier.ID,
) (application.PostPublishReceipt, [32]byte, bool, error) {
	port.reads++

	return port.receipt, port.hash, port.replay, nil
}

func (port *postPublishPort) AcceptPostPublish(
	_ context.Context, _ identifier.ID, _ application.AuditContext, _ content.PostPublish, _ [32]byte,
) (application.PostPublishReceipt, error) {
	port.writes++

	return port.receipt, nil
}

func TestPublishPostAuthorizationAndRepeat(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	base, restore := newLinkRestorePort(t, auth)
	observed := restore.Target()
	target := content.PostPublishTarget{
		PostID: observed.LinkID, SharedRevisionID: observed.ExpectedRevisionID,
		LocaleRevisionID: base.result.State.Head.RevisionID,
		Locale:           locale.English, Mode: content.PublishLocaleAndShared,
	}
	command, err := content.NewPostPublish(restore.CommandID(), target)
	require.NoError(t, err)

	port := postPublishPort{linkRestorePort: *base, receipt: application.PostPublishReceipt{
		PostID: target.PostID, Locale: target.Locale, SharedRevisionID: target.SharedRevisionID,
		LocaleRevisionID: target.LocaleRevisionID, FirstPublishedAt: time.Unix(123, 0),
	}}
	port.hash, err = command.Fingerprint()
	require.NoError(t, err)

	service, err := application.NewPostPublishService(&port)
	require.NoError(t, err)
	scope := fixtureScope(ctx, t, auth)

	port.commitError = errPrivateLinkCreation
	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostPublishUnavailable)
	require.Zero(t, receipt)

	port.commitError, port.replay = nil, true
	receipt, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, port.receipt, receipt)

	target.Mode = content.PublishLocaleOnly
	changed, err := content.NewPostPublish(command.CommandID(), target)
	require.NoError(t, err)

	_, err = service.Apply(ctx, scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	require.Equal(t, 1, port.writes)

	port.found = false
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Equal(t, 3, port.reads)
}
