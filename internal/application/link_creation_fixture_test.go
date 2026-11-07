package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPrivateLinkCreation = errors.New("synthetic private link creation diagnostic")

type externalLinkCreationPort struct {
	actor                  identity.User
	found, replay          bool
	receipt                application.ExternalLinkCreationReceipt
	hash                   [32]byte
	beginError, actorError error
	readError, writeError  error
	commitError            error
	reads, writes, commits int
	cancel                 context.CancelFunc
	lockedActor, readActor identifier.ID
	commandID              identifier.ID
	audit                  application.AuditContext
	accepted               content.ExternalLinkCreation
	acceptedHash           [32]byte
}

func externalLinkCreationFixture(
	t *testing.T, auth *authFixture,
) (*externalLinkCreationPort, content.ExternalLinkCreation) {
	t.Helper()

	commandID, err := identifier.Parse("019f3850-0000-7000-8000-000000000011")
	require.NoError(t, err)
	target, err := content.NewExternalLinkTarget("https://example.com/editorial")
	require.NoError(t, err)
	title, err := content.NewExternalLinkTranslation(locale.Ukrainian, "  Посилання  ")
	require.NoError(t, err)
	command, err := content.NewExternalLinkCreation(commandID, target, title)
	require.NoError(t, err)
	hash, err := command.Fingerprint()
	require.NoError(t, err)

	var fixture externalLinkCreationPort

	fixture.actor, fixture.found, fixture.hash = auth.user, true, hash
	fixture.receipt = application.ExternalLinkCreationReceipt{
		ExternalLinkID: commandID, GlobalRevisionID: commandID, LocaleRevisionID: commandID,
	}

	return &fixture, command
}

func (fixture *externalLinkCreationPort) TransactExternalLinkCreation(
	_ context.Context, work func(application.ExternalLinkCreationTransaction) error,
) error {
	if fixture.beginError != nil {
		return fixture.beginError
	}

	err := work(fixture)
	if err != nil {
		return err
	}

	fixture.commits++

	return fixture.commitError
}

func (fixture *externalLinkCreationPort) LockActor(
	_ context.Context, actor identifier.ID,
) (identity.User, bool, error) {
	fixture.lockedActor = actor

	return fixture.actor, fixture.found, fixture.actorError
}

func (fixture *externalLinkCreationPort) FindExternalLinkCreation(
	_ context.Context, actor, commandID identifier.ID,
) (application.ExternalLinkCreationReceipt, [32]byte, bool, error) {
	fixture.reads++
	fixture.readActor, fixture.commandID = actor, commandID

	return fixture.receipt, fixture.hash, fixture.replay, fixture.readError
}

func (fixture *externalLinkCreationPort) AcceptExternalLinkCreation(
	_ context.Context, _ identifier.ID, audit application.AuditContext,
	command content.ExternalLinkCreation, hash [32]byte,
) (application.ExternalLinkCreationReceipt, error) {
	fixture.writes++
	fixture.audit, fixture.accepted, fixture.acceptedHash = audit, command, hash

	if fixture.cancel != nil {
		fixture.cancel()
	}

	return fixture.receipt, fixture.writeError
}
