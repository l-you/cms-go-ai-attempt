package content_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkRestoreFingerprintBindsScopeHeadAndSource(t *testing.T) {
	t.Parallel()

	commandID, target, source := tagWriteFixture(t)
	link := content.ExternalLinkRestoreTarget{
		LinkID: target.TagID, Locale: "", ExpectedRevisionID: target.ExpectedRevisionID, ExpectedVersion: 2,
	}

	command, err := content.NewExternalLinkRestore(commandID, link, source)
	require.NoError(t, err)
	assert.Equal(t, commandID, command.CommandID())
	assert.Equal(t, link, command.Target())
	assert.Equal(t, source, command.SourceRevisionID())
	baseline := externalLinkRestoreHash(t, commandID, link, source)

	assert.Equal(t, baseline, externalLinkRestoreHash(t, source, link, source))
	assert.NotEqual(t, baseline, externalLinkRestoreHash(t, commandID, link, commandID))

	alternate := link
	alternate.Locale = locale.Ukrainian
	assert.NotEqual(t, baseline, externalLinkRestoreHash(t, commandID, alternate, source))
	alternate = link
	alternate.ExpectedVersion++
	assert.NotEqual(t, baseline, externalLinkRestoreHash(t, commandID, alternate, source))
	alternate = link
	alternate.ExpectedRevisionID = commandID
	assert.NotEqual(t, baseline, externalLinkRestoreHash(t, commandID, alternate, source))
	alternate = link
	alternate.LinkID = commandID
	assert.NotEqual(t, baseline, externalLinkRestoreHash(t, commandID, alternate, source))
}

func TestExternalLinkRestoreRejectsInvalidIdentifiersAndVersion(t *testing.T) {
	t.Parallel()

	commandID, target, source := tagWriteFixture(t)
	link := content.ExternalLinkRestoreTarget{
		LinkID: target.TagID, Locale: locale.Ukrainian, ExpectedRevisionID: target.ExpectedRevisionID, ExpectedVersion: 1,
	}

	_, err := content.NewExternalLinkRestore(identifier.ID{}, link, source)
	require.Error(t, err)
	_, err = content.NewExternalLinkRestore(commandID, link, identifier.ID{})
	require.Error(t, err)
	_, err = (content.ExternalLinkRestore{}).Fingerprint()
	require.Error(t, err)

	invalid := link
	invalid.Locale = locale.Code("uk")
	_, err = content.NewExternalLinkRestore(commandID, invalid, source)
	require.Error(t, err)

	invalid = link
	invalid.ExpectedVersion = 0
	_, err = content.NewExternalLinkRestore(commandID, invalid, source)
	require.Error(t, err)

	invalid = link
	invalid.ExpectedRevisionID = identifier.ID{}
	_, err = content.NewExternalLinkRestore(commandID, invalid, source)
	require.Error(t, err)

	invalid = link
	invalid.LinkID = identifier.ID{}
	_, err = content.NewExternalLinkRestore(commandID, invalid, source)
	require.Error(t, err)
}

func externalLinkRestoreHash(
	t *testing.T, commandID identifier.ID, target content.ExternalLinkRestoreTarget, source identifier.ID,
) [32]byte {
	t.Helper()

	command, err := content.NewExternalLinkRestore(commandID, target, source)
	require.NoError(t, err)
	hash, err := command.Fingerprint()
	require.NoError(t, err)

	return hash
}
