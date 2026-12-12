package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type linkRestorePort struct {
	externalLinkCreationPort

	current application.ExternalLinkRestoreState
	result  application.ExternalLinkRestoreReceipt
	locks   int
}

func (port *linkRestorePort) TransactExternalLinkRestore(
	_ context.Context, work func(application.ExternalLinkRestoreTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *linkRestorePort) FindExternalLinkRestore(
	_ context.Context, _, _ identifier.ID,
) (application.ExternalLinkRestoreReceipt, [32]byte, bool, error) {
	port.reads++

	return port.result, port.hash, port.replay, nil
}

func (port *linkRestorePort) LockExternalLinkRestore(
	_ context.Context, _ identifier.ID, _ locale.Code,
) (application.ExternalLinkRestoreState, bool, error) {
	port.locks++

	return port.current, true, nil
}

func (port *linkRestorePort) AcceptExternalLinkRestore(
	_ context.Context, _ identifier.ID, _ application.AuditContext, _ content.ExternalLinkRestore, _ [32]byte,
) (application.ExternalLinkRestoreReceipt, error) {
	port.writes++

	return port.result, nil
}

func TestExternalLinkRestoreReplaysBeforeCheckingHeadAndWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	port, command := newLinkRestorePort(t, auth)
	service, err := application.NewExternalLinkRestoreService(port)
	require.NoError(t, err)

	scope := fixtureScope(ctx, t, auth)
	port.commitError = errPrivateLinkCreation
	receipt, err := service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkRestoreUnavailable)
	assert.NotContains(t, err.Error(), errPrivateLinkCreation.Error())
	assert.Zero(t, receipt)
	assert.Equal(t, 1, port.writes)

	port.commitError, port.replay = nil, true
	port.current = port.result.State
	receipt, err = service.Restore(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.result, receipt)
	assert.Equal(t, 1, port.locks)
	assert.Equal(t, 1, port.writes)

	port.hash[0] ^= 1
	receipt, err = service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	assert.Zero(t, receipt)

	port.found = false
	receipt, err = service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, receipt)
	assert.Equal(t, 3, port.reads)
}

func TestExternalLinkRestoreRejectsStaleHeadAndRetiredLocale(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Owner, true)
	port, command := newLinkRestorePort(t, auth)
	service, err := application.NewExternalLinkRestoreService(port)
	require.NoError(t, err)

	scope := fixtureScope(ctx, t, auth)
	port.current.Retired = true
	receipt, err := service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkRestoreRetired)
	assert.Zero(t, receipt)

	port.current = port.result.State
	receipt, err = service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkRestoreStale)

	var stale application.ExternalLinkRestoreStaleError

	require.ErrorAs(t, err, &stale)
	assert.Equal(t, port.current, stale.Current)
	assert.Zero(t, receipt)
	assert.Zero(t, port.writes)
}

func TestExternalLinkRestoreAllowsSharedRestoreOnRetiredLink(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	port, localized := newLinkRestorePort(t, auth)
	target := localized.Target()
	target.Locale = ""

	command, err := content.NewExternalLinkRestore(localized.CommandID(), target, localized.SourceRevisionID())
	require.NoError(t, err)

	port.current.Retired = true
	port.result.Locale = ""

	service, err := application.NewExternalLinkRestoreService(port)
	require.NoError(t, err)

	scope := fixtureScope(ctx, t, auth)
	receipt, err := service.Restore(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.result, receipt)
	assert.False(t, receipt.State.Retired)

	port.result.State.Head.RevisionID = command.SourceRevisionID()
	receipt, err = service.Restore(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkRestoreUnavailable)
	assert.Zero(t, receipt)
}

func newLinkRestorePort(t *testing.T, auth *authFixture) (*linkRestorePort, content.ExternalLinkRestore) {
	t.Helper()

	base, creation := externalLinkCreationFixture(t, auth)
	commandID := creation.CommandID()
	target := content.ExternalLinkRestoreTarget{
		LinkID: auth.user.ID(), Locale: locale.Ukrainian, ExpectedRevisionID: commandID, ExpectedVersion: 2,
	}
	command, err := content.NewExternalLinkRestore(commandID, target, auth.user.ID())
	require.NoError(t, err)
	hash, err := command.Fingerprint()
	require.NoError(t, err)
	resultID, err := identifier.Parse("019f3850-0000-7000-8000-000000000012")
	require.NoError(t, err)

	var port linkRestorePort

	port.externalLinkCreationPort = *base
	port.hash = hash
	port.current = application.ExternalLinkRestoreState{
		Head: application.MetadataHead{RevisionID: commandID, Version: 2}, Retired: false,
	}
	port.result = application.ExternalLinkRestoreReceipt{
		LinkID: target.LinkID, Locale: target.Locale,
		State: application.ExternalLinkRestoreState{
			Head: application.MetadataHead{RevisionID: resultID, Version: 3}, Retired: false,
		},
	}

	return &port, command
}
