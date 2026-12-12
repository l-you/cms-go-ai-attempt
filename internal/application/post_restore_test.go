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

type postRestorePort struct {
	linkRestorePort

	receipt application.PostRestoreReceipt
}

func (port *postRestorePort) TransactPostRestore(
	_ context.Context, work func(application.PostRestoreTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *postRestorePort) FindPostRestore(
	_ context.Context, _, _ identifier.ID,
) (application.PostRestoreReceipt, [32]byte, bool, error) {
	port.reads++

	return port.receipt, port.hash, port.replay, nil
}

func (port *postRestorePort) AcceptPostRestore(
	_ context.Context, _ identifier.ID, _ application.AuditContext, _ content.PostRestore, _ [32]byte,
) (application.PostRestoreReceipt, error) {
	port.writes++

	return port.receipt, nil
}

func TestPostRestoreAuthorizationAndIdempotentReceipt(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	port, command := newPostRestorePort(t, auth)
	service, err := application.NewPostRestoreService(port)
	require.NoError(t, err)
	scope := fixtureScope(ctx, t, auth)

	port.commitError = errPrivateLinkCreation
	result, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostRestoreUnavailable)
	require.Zero(t, result)

	port.commitError, port.replay = nil, true
	result, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, port.receipt, result)

	changed := command.Target()
	changed.SourceRevisionID = changed.ExpectedRevisionID
	conflict, err := content.NewPostRestore(command.CommandID(), changed)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, conflict)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	require.Equal(t, 1, port.writes)

	port.found = false
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Equal(t, 3, port.reads)
}

func newPostRestorePort(t *testing.T, auth *authFixture) (*postRestorePort, content.PostRestore) {
	t.Helper()

	base, fixture := newLinkRestorePort(t, auth)
	observed := fixture.Target()
	target := content.PostRestoreTarget{
		PostID: observed.LinkID, ExpectedRevisionID: observed.ExpectedRevisionID,
		SourceRevisionID: fixture.SourceRevisionID(), Locale: locale.English,
	}
	command, err := content.NewPostRestore(fixture.CommandID(), target)
	require.NoError(t, err)

	port := &postRestorePort{
		linkRestorePort: *base,
		receipt: application.PostRestoreReceipt{
			PostID: target.PostID, Locale: target.Locale, SourceRevisionID: target.SourceRevisionID,
			Head: base.result.State.Head,
		},
	}
	port.hash, err = command.Fingerprint()
	require.NoError(t, err)

	return port, command
}

func TestPostRestoreRejectsMismatchedReceiptSource(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	port, command := newPostRestorePort(t, auth)
	service, err := application.NewPostRestoreService(port)
	require.NoError(t, err)

	port.receipt.SourceRevisionID = command.Target().ExpectedRevisionID
	result, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.ErrorIs(t, err, application.ErrPostRestoreUnavailable)
	require.Zero(t, result)
}
