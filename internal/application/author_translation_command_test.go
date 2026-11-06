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

func TestAuthorTranslationCommandChecksHeadBeforeWrite(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth, port, command := authorTranslationFixture(t, identity.Editor)
	service, err := application.NewAuthorTranslationService(port)
	require.NoError(t, err)
	receipt, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.NoError(t, err)
	assert.Equal(t, port.receipt, receipt)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt, translationHead, translationWrite,
		translationCommit}, port.steps)
	assert.Equal(t, trustedAuthRequestID, port.audit.RequestID)
	assert.Equal(t, command, port.written)

	port.steps = nil
	port.current = port.receipt.Head
	stale, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.ErrorIs(t, err, application.ErrAuthorTranslationStale)
	detail, ok := errors.AsType[application.AuthorTranslationStaleError](err)
	require.True(t, ok)
	assert.Equal(t, port.current, detail.Current)
	assert.Zero(t, stale)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt, translationHead}, port.steps)
}

func TestAuthorTranslationCommandReplaysOnlyWithFreshAuthority(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth, port, command := authorTranslationFixture(t, identity.Owner)
	port.replay = true
	port.current = port.receipt.Head
	service, err := application.NewAuthorTranslationService(port)
	require.NoError(t, err)

	receipt, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.NoError(t, err)
	assert.Equal(t, port.receipt, receipt)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt, translationCommit}, port.steps)

	port.steps = nil
	port.hash[0] ^= 1
	conflicting, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	assert.Zero(t, conflicting)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt}, port.steps)

	port.steps = nil
	port.actor, err = identity.NewUser(auth.user.ID(), auth.user.IdentityID(), auth.user.Email(), identity.Owner, false)
	require.NoError(t, err)
	denied, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, denied)
	assert.Equal(t, []authorTranslationStep{translationActor}, port.steps)
}

func TestAuthorTranslationCommandWithholdsReceiptOnCommitFailure(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth, port, command := authorTranslationFixture(t, identity.Editor)
	port.commitError = errPrivateAuthorCreation
	service, err := application.NewAuthorTranslationService(port)
	require.NoError(t, err)

	receipt, err := service.Apply(ctx, fixtureScope(ctx, t, auth), command)
	require.ErrorIs(t, err, application.ErrAuthorTranslationUnavailable)
	assert.NotContains(t, err.Error(), errPrivateAuthorCreation.Error())
	assert.Zero(t, receipt)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt, translationHead, translationWrite,
		translationCommit}, port.steps)
}

type authorTranslationStep uint8

const (
	translationActor authorTranslationStep = iota + 1
	translationReceipt
	translationHead
	translationWrite
	translationCommit
)

type authorTranslationPort struct {
	actor       identity.User
	receipt     application.AuthorTranslationReceipt
	hash        [32]byte
	current     application.AuthorHead
	absent      bool
	replay      bool
	commitError error
	steps       []authorTranslationStep
	audit       application.AuditContext
	written     content.AuthorTranslationCommand
}

func authorTranslationFixture(
	t *testing.T, role identity.Role,
) (*authFixture, *authorTranslationPort, content.AuthorTranslationCommand) {
	t.Helper()

	auth := newAuthFixture(t, role, true)
	authorID, err := identifier.Parse("019f3850-0000-7000-8000-000000000031")
	require.NoError(t, err)
	revisionID, err := identifier.Parse("019f3850-0000-7000-8000-000000000032")
	require.NoError(t, err)
	resultID, err := identifier.Parse("019f3850-0000-7000-8000-000000000033")
	require.NoError(t, err)

	target := content.AuthorTranslationTarget{
		AuthorID: authorID, Locale: locale.English, ExpectedRevisionID: revisionID, ExpectedVersion: 1,
	}
	command, err := content.NewAuthorTranslationRestore(authorID, target, revisionID)
	require.NoError(t, err)
	fingerprint, err := command.Fingerprint()
	require.NoError(t, err)

	var port authorTranslationPort

	port.actor = auth.user
	port.receipt = application.AuthorTranslationReceipt{
		AuthorID: authorID, Locale: locale.English, Head: application.AuthorHead{RevisionID: resultID, Version: 2},
	}
	port.hash = fingerprint
	port.current = application.AuthorHead{RevisionID: revisionID, Version: 1}

	return auth, &port, command
}

func (port *authorTranslationPort) TransactAuthorTranslation(
	_ context.Context, work func(application.AuthorTranslationTransaction) error,
) error {
	err := work(port)
	if err != nil {
		return err
	}

	port.steps = append(port.steps, translationCommit)

	return port.commitError
}

func (port *authorTranslationPort) LockActor(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	port.steps = append(port.steps, translationActor)

	return port.actor, true, nil
}

func (port *authorTranslationPort) FindAuthorTranslationReceipt(
	_ context.Context, _, _ identifier.ID,
) (application.AuthorTranslationReceipt, [32]byte, bool, error) {
	port.steps = append(port.steps, translationReceipt)

	return port.receipt, port.hash, port.replay, nil
}

func (port *authorTranslationPort) LockAuthorTranslation(
	_ context.Context, _ identifier.ID, _ locale.Code,
) (application.AuthorHead, bool, error) {
	port.steps = append(port.steps, translationHead)

	return port.current, !port.absent, nil
}

func (port *authorTranslationPort) AcceptAuthorTranslation(
	_ context.Context, _ identifier.ID, audit application.AuditContext,
	command content.AuthorTranslationCommand, _ [32]byte,
) (application.AuthorTranslationReceipt, error) {
	port.steps = append(port.steps, translationWrite)
	port.audit = audit
	port.written = command

	return port.receipt, nil
}

func TestAuthorTranslationAddRequiresAbsentLocaleAndReplaysInitialReceipt(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth, port, original := authorTranslationFixture(t, identity.Editor)
	text, err := content.NewAuthorTranslation(original.Target().Locale, "New text", nil)
	require.NoError(t, err)
	add, err := content.NewAuthorTranslationAdd(original.CommandID(), original.Target().AuthorID, text)
	require.NoError(t, err)

	port.receipt.Head.Version = 1
	port.absent = true
	service, err := application.NewAuthorTranslationService(port)
	require.NoError(t, err)

	accepted, err := service.Apply(ctx, fixtureScope(ctx, t, auth), add)
	require.NoError(t, err)
	assert.Equal(t, port.receipt, accepted)
	assert.Equal(t, add, port.written)

	port.absent = false
	port.steps = nil
	port.current = accepted.Head
	stale, err := service.Apply(ctx, fixtureScope(ctx, t, auth), add)
	require.ErrorIs(t, err, application.ErrAuthorTranslationStale)
	assert.Zero(t, stale)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt, translationHead}, port.steps)

	port.replay = true
	port.current.Version++
	port.hash, err = add.Fingerprint()
	require.NoError(t, err)

	port.steps = nil

	replayed, err := service.Apply(ctx, fixtureScope(ctx, t, auth), add)
	require.NoError(t, err)
	assert.Equal(t, accepted, replayed)
	assert.Equal(t, []authorTranslationStep{translationActor, translationReceipt, translationCommit}, port.steps)
}
