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
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteReplaysBeforeReadingNewerHead(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := tagWriteServiceFixture(ctx, t)
	command, err := content.NewTagRetire(target.TagID, target)
	require.NoError(t, err)
	service, err := application.NewTagWriteService(port)
	require.NoError(t, err)
	accepted, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.receipt, accepted)
	assert.Equal(t, command, port.command)

	port.replay = true
	port.current = accepted.State
	replayed, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, accepted, replayed)
	assert.Equal(t, 1, port.headReads)

	port.hash[0] ^= 1
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrCommandConflict)
}

func TestTagWriteChecksCurrentAuthorityAndWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := tagWriteServiceFixture(ctx, t)
	service, err := application.NewTagWriteService(port)
	require.NoError(t, err)
	command, err := content.NewTagRetire(target.TagID, target)
	require.NoError(t, err)

	port.commitError = errPrivateAuthorCreation
	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrTagWriteUnavailable)
	assert.Zero(t, receipt)
	assert.NotContains(t, err.Error(), errPrivateAuthorCreation.Error())

	user := port.actor
	port.actor, err = identity.NewUser(user.ID(), user.IdentityID(), user.Email(), user.Role(), false)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Equal(t, 1, port.headReads)
}

func TestTagWriteChecksScopeHeadBeforeSaving(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := tagWriteServiceFixture(ctx, t)
	service, err := application.NewTagWriteService(port)
	require.NoError(t, err)
	command, err := content.NewTagRetire(target.TagID, target)
	require.NoError(t, err)

	port.current = port.receipt.State
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrTagWriteStale)

	stale, ok := errors.AsType[application.TagWriteStaleError](err)
	require.True(t, ok)
	assert.Equal(t, port.current, stale.Current)
	assert.Zero(t, port.command)

	target.ExpectedRevisionID, target.ExpectedVersion = port.current.Head.RevisionID, port.current.Head.Version
	command, err = content.NewTagRetire(target.TagID, target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrTagRetired)

	restore, err := content.NewTagRestore(target.TagID, target, port.original.RevisionID)
	require.NoError(t, err)

	port.receipt.State.Head = application.MetadataHead{RevisionID: port.actor.ID(), Version: 3}
	port.receipt.State.Retired = false
	_, err = service.Apply(ctx, scope, restore)
	require.NoError(t, err)
}

func TestTagWriteAddsOnlyAbsentLocale(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := tagWriteServiceFixture(ctx, t)
	service, err := application.NewTagWriteService(port)
	require.NoError(t, err)
	text, err := content.NewTagTranslation(locale.Ukrainian, "Назва")
	require.NoError(t, err)
	command, err := content.NewTagLocaleAdd(target.TagID, target.TagID, text)
	require.NoError(t, err)

	port.found = false
	port.receipt.Locale = locale.Ukrainian
	port.receipt.State = application.TagWriteState{Head: port.original, Retired: false}
	_, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)

	port.found = true
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrTagWriteStale)
}

func TestTagWriteNoOpReceiptRequiresAnEdit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope, port, target := tagWriteServiceFixture(ctx, t)
	service, err := application.NewTagWriteService(port)
	require.NoError(t, err)
	name, err := content.NewTagIdentifier("same")
	require.NoError(t, err)
	command, err := content.NewTagIdentifierEdit(target.TagID, target, name)
	require.NoError(t, err)

	port.receipt.State = port.current
	accepted, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.current, accepted.State)

	retire, err := content.NewTagRetire(target.TagID, target)
	require.NoError(t, err)
	denied, err := service.Apply(ctx, scope, retire)
	require.ErrorIs(t, err, application.ErrTagWriteUnavailable)
	assert.Zero(t, denied)
}

type tagWritePort struct {
	actor       identity.User
	original    application.MetadataHead
	current     application.TagWriteState
	receipt     application.TagWriteReceipt
	command     content.TagWriteCommand
	hash        [32]byte
	found       bool
	replay      bool
	headReads   int
	commitError error
}

func tagWriteServiceFixture(
	ctx context.Context, t *testing.T,
) (*application.AuthScope, *tagWritePort, content.TagWriteTarget) {
	t.Helper()

	auth := newAuthFixture(t, identity.Editor, true)
	tag, err := identifier.Parse("019f3850-0000-7000-8000-000000000051")
	require.NoError(t, err)
	head, err := identifier.Parse("019f3850-0000-7000-8000-000000000052")
	require.NoError(t, err)
	next, err := identifier.Parse("019f3850-0000-7000-8000-000000000053")
	require.NoError(t, err)

	var port tagWritePort

	port.actor, port.found = auth.user, true
	port.original = application.MetadataHead{RevisionID: head, Version: 1}
	port.current = application.TagWriteState{Head: port.original, Retired: false}
	port.receipt = application.TagWriteReceipt{
		TagID: tag, Locale: "",
		State: application.TagWriteState{Head: application.MetadataHead{RevisionID: next, Version: 2}, Retired: true},
	}

	return fixtureScope(ctx, t, auth), &port,
		content.TagWriteTarget{TagID: tag, Locale: "", ExpectedRevisionID: head, ExpectedVersion: 1}
}

func (port *tagWritePort) TransactTagWrite(
	_ context.Context, work func(application.TagWriteTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	return port.commitError
}

func (port *tagWritePort) LockActor(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	return port.actor, true, nil
}

func (port *tagWritePort) FindTagWriteReceipt(
	_ context.Context, _, _ identifier.ID,
) (application.TagWriteReceipt, [32]byte, bool, error) {
	return port.receipt, port.hash, port.replay, nil
}

func (port *tagWritePort) LockTagWrite(
	_ context.Context, _ identifier.ID, _ locale.Code,
) (application.TagWriteState, bool, error) {
	port.headReads++

	return port.current, port.found, nil
}

func (port *tagWritePort) AcceptTagWrite(
	_ context.Context, _ identifier.ID, _ application.AuditContext, command content.TagWriteCommand, hash [32]byte,
) (application.TagWriteReceipt, error) {
	port.command, port.hash = command, hash

	return port.receipt, nil
}
