package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorSharedCommandReplaysRetirementWithFreshAuthority(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := authorSharedServiceFixture(ctx, t)
	service, err := application.NewAuthorSharedService(port)
	require.NoError(t, err)
	retire, err := content.NewAuthorSharedRetire(target.AuthorID, target)
	require.NoError(t, err)

	port.receipt.State.Retired = true

	accepted, err := service.Apply(ctx, scope, retire)
	require.NoError(t, err)
	assert.Equal(t, port.receipt, accepted)
	assert.Equal(t, retire, port.command)
	assert.Equal(t, trustedAuthRequestID, port.audit.RequestID)

	port.replay = true
	port.current = accepted.State
	replayed, err := service.Apply(ctx, scope, retire)
	require.NoError(t, err)
	assert.Equal(t, accepted, replayed)
	assert.Equal(t, 1, port.headReads)

	restore, err := content.NewAuthorSharedRestore(retire.CommandID(), target, target.ExpectedRevisionID)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, restore)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	user := port.actor
	port.actor, err = identity.NewUser(user.ID(), user.IdentityID(), user.Email(), user.Role(), false)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, retire)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Equal(t, 3, port.receiptReads)
}

func TestAuthorSharedCommandOnlyRestoresAgainstCurrentRetiredHead(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := authorSharedServiceFixture(ctx, t)
	service, err := application.NewAuthorSharedService(port)
	require.NoError(t, err)
	restore, err := content.NewAuthorSharedRestore(target.AuthorID, target, target.ExpectedRevisionID)
	require.NoError(t, err)

	port.current.Head = port.receipt.State.Head
	port.current.Retired = true

	_, err = service.Apply(ctx, scope, restore)
	require.ErrorIs(t, err, application.ErrAuthorSharedStale)
	stale, ok := errors.AsType[application.AuthorSharedStaleError](err)
	require.True(t, ok)
	assert.Equal(t, port.current, stale.Current)
	assert.Zero(t, port.command)

	target.ExpectedRevisionID = port.current.Head.RevisionID
	target.ExpectedVersion = port.current.Head.Version
	retire, err := content.NewAuthorSharedRetire(target.AuthorID, target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, retire)
	require.ErrorIs(t, err, application.ErrAuthorSharedRetired)
	assert.Zero(t, port.command)

	restore, err = content.NewAuthorSharedRestore(target.AuthorID, target, restore.SourceRevisionID())
	require.NoError(t, err)

	port.receipt.State.Head = application.AuthorHead{RevisionID: port.actor.ID(), Version: target.ExpectedVersion + 1}
	accepted, err := service.Apply(ctx, scope, restore)
	require.NoError(t, err)
	assert.False(t, accepted.State.Retired)
	assert.Equal(t, restore, port.command)
}

func TestAuthorSharedCommandWithholdsUnchangedReceiptOnFailedCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := authorSharedServiceFixture(ctx, t)
	service, err := application.NewAuthorSharedService(port)
	require.NoError(t, err)
	profile, err := content.NewAuthorProfile("Author", port.actor.ID(), identifier.ID{})
	require.NoError(t, err)
	edit, err := content.NewAuthorSharedEdit(target.AuthorID, target, profile)
	require.NoError(t, err)

	port.receipt.State = port.current
	port.commitError = errPrivateAuthorCreation

	receipt, err := service.Apply(ctx, scope, edit)
	require.ErrorIs(t, err, application.ErrAuthorSharedUnavailable)
	assert.Zero(t, receipt)
	assert.NotContains(t, err.Error(), errPrivateAuthorCreation.Error())

	port.commitError = nil
	receipt, err = service.Apply(ctx, scope, edit)
	require.NoError(t, err)
	assert.Equal(t, port.current, receipt.State)
}

type authorSharedPort struct {
	actor        identity.User
	receipt      application.AuthorSharedReceipt
	current      application.AuthorSharedState
	command      content.AuthorSharedCommand
	audit        application.AuditContext
	hash         [32]byte
	headReads    int
	receiptReads int
	replay       bool
	commitError  error
}

func authorSharedServiceFixture(
	ctx context.Context, t *testing.T,
) (*application.AuthScope, *authorSharedPort, content.AuthorSharedTarget) {
	t.Helper()

	auth := newAuthFixture(t, identity.Editor, true)
	authorID, err := identifier.Parse("019f3850-0000-7000-8000-000000000041")
	require.NoError(t, err)
	headID, err := identifier.Parse("019f3850-0000-7000-8000-000000000042")
	require.NoError(t, err)
	resultID, err := identifier.Parse("019f3850-0000-7000-8000-000000000043")
	require.NoError(t, err)

	target := content.AuthorSharedTarget{AuthorID: authorID, ExpectedRevisionID: headID, ExpectedVersion: 1}

	var port authorSharedPort

	port.actor = auth.user
	port.current = application.AuthorSharedState{
		Head: application.AuthorHead{RevisionID: headID, Version: 1}, Retired: false,
	}
	port.receipt = application.AuthorSharedReceipt{
		AuthorID: authorID,
		State: application.AuthorSharedState{
			Head: application.AuthorHead{RevisionID: resultID, Version: 2}, Retired: false,
		},
	}

	return fixtureScope(ctx, t, auth), &port, target
}

func (port *authorSharedPort) TransactAuthorShared(
	_ context.Context, work func(application.AuthorSharedTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *authorSharedPort) LockActor(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	return port.actor, true, nil
}

func (port *authorSharedPort) FindAuthorSharedReceipt(
	_ context.Context, _, _ identifier.ID,
) (application.AuthorSharedReceipt, [32]byte, bool, error) {
	port.receiptReads++

	return port.receipt, port.hash, port.replay, nil
}

func (port *authorSharedPort) LockAuthorShared(
	_ context.Context, _ identifier.ID,
) (application.AuthorSharedState, bool, error) {
	port.headReads++

	return port.current, true, nil
}

func (port *authorSharedPort) AcceptAuthorShared(
	_ context.Context, _ identifier.ID, audit application.AuditContext,
	command content.AuthorSharedCommand, hash [32]byte,
) (application.AuthorSharedReceipt, error) {
	port.command = command
	port.audit = audit
	port.hash = hash

	return port.receipt, nil
}
