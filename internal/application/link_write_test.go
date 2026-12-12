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

type linkWritePort struct {
	linkRestorePort

	state application.ExternalLinkWriteState
	saved application.ExternalLinkWriteReceipt
}

func (port *linkWritePort) TransactExternalLinkWrite(
	_ context.Context, work func(application.ExternalLinkWriteTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *linkWritePort) FindExternalLinkWrite(
	_ context.Context, _, _ identifier.ID,
) (application.ExternalLinkWriteReceipt, [32]byte, bool, error) {
	return port.saved, port.hash, port.replay, nil
}

func (port *linkWritePort) LockExternalLinkWrite(
	_ context.Context, _ identifier.ID, _ locale.Code,
) (application.ExternalLinkWriteState, error) {
	port.locks++

	return port.state, nil
}

func (port *linkWritePort) AcceptExternalLinkWrite(
	_ context.Context, _ identifier.ID, _ application.AuditContext, _ content.ExternalLinkWrite, _ [32]byte,
) (application.ExternalLinkWriteReceipt, error) {
	port.writes++

	return port.saved, nil
}

func externalLinkLocaleAddFixture(t *testing.T, restore content.ExternalLinkRestore) content.ExternalLinkWrite {
	t.Helper()

	text, err := content.NewExternalLinkTranslation(locale.Ukrainian, "  Точна назва  ")
	require.NoError(t, err)
	command, err := content.NewExternalLinkLocaleAdd(restore.CommandID(), restore.Target().LinkID, text)
	require.NoError(t, err)

	return command
}

func TestExternalLinkWriteChecksLocaleAndReplaysCommittedHead(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	base, restore := newLinkRestorePort(t, auth)
	command := externalLinkLocaleAddFixture(t, restore)
	hash, err := command.Fingerprint()
	require.NoError(t, err)

	var port linkWritePort

	port.linkRestorePort = *base
	port.hash = hash
	port.state = application.ExternalLinkWriteState{
		Head: base.current.Head, HasHead: true, Retired: false, LocaleEnabled: true,
	}
	port.saved = application.ExternalLinkWriteReceipt{
		LinkID: restore.Target().LinkID, Locale: locale.Ukrainian,
		Head: application.MetadataHead{RevisionID: base.result.State.Head.RevisionID, Version: 1}, Retired: false,
	}

	service, err := application.NewExternalLinkWriteService(&port)
	require.NoError(t, err)
	scope := fixtureScope(ctx, t, auth)
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkWriteStale)
	assert.Zero(t, port.writes)

	port.state.HasHead, port.state.LocaleEnabled = false, false
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkWriteLocaleDisabled)
	assert.Zero(t, port.writes)

	port.state.LocaleEnabled, port.commitError = true, errPrivateLinkCreation
	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrExternalLinkWriteUnavailable)
	assert.Zero(t, receipt)
	assert.NotContains(t, err.Error(), errPrivateLinkCreation.Error())

	port.commitError = nil
	receipt, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.saved, receipt)

	port.replay, port.state.LocaleEnabled = true, false
	receipt, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.saved, receipt)
	assert.Equal(t, 4, port.locks)
	assert.Equal(t, 2, port.writes)
}
