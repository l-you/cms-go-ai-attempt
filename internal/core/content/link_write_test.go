package content_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkWriteCommandsBindExactPayloadAndScope(t *testing.T) {
	t.Parallel()

	commandID, base, retryID := tagWriteFixture(t)
	shared := content.ExternalLinkRestoreTarget{
		LinkID: base.TagID, Locale: "", ExpectedRevisionID: base.ExpectedRevisionID, ExpectedVersion: 1,
	}
	url, err := content.NewExternalLinkTarget("HTTPS://EXAMPLE.COM:443/")
	require.NoError(t, err)
	equivalent, err := content.NewExternalLinkTarget("https://example.com/")
	require.NoError(t, err)
	edit, err := content.NewExternalLinkTargetEdit(commandID, shared, url)
	require.NoError(t, err)
	retry, err := content.NewExternalLinkTargetEdit(retryID, shared, equivalent)
	require.NoError(t, err)
	retire, err := content.NewExternalLinkRetire(commandID, shared)
	require.NoError(t, err)
	assert.Equal(t, content.ExternalLinkEditTarget, edit.Action())
	assert.Equal(t, commandID, edit.CommandID())
	assert.Equal(t, equivalent, edit.URL())
	assert.Equal(t, linkWriteHash(t, edit), linkWriteHash(t, retry))
	assert.NotEqual(t, linkWriteHash(t, edit), linkWriteHash(t, retire))

	localized := shared
	localized.Locale = locale.Ukrainian
	title, err := content.NewExternalLinkTranslation(locale.Ukrainian, "  Назва  ")
	require.NoError(t, err)
	trimmed, err := content.NewExternalLinkTranslation(locale.Ukrainian, "Назва")
	require.NoError(t, err)
	titleEdit, err := content.NewExternalLinkTitleEdit(commandID, localized, title)
	require.NoError(t, err)
	otherTitle, err := content.NewExternalLinkTitleEdit(commandID, localized, trimmed)
	require.NoError(t, err)
	add, err := content.NewExternalLinkLocaleAdd(commandID, shared.LinkID, title)
	require.NoError(t, err)
	assert.Equal(t, title, titleEdit.Translation())
	assert.Equal(t, locale.Ukrainian, add.Target().Locale)
	assert.Zero(t, add.Target().ExpectedVersion)
	assert.NotEqual(t, linkWriteHash(t, titleEdit), linkWriteHash(t, otherTitle))
	assert.NotEqual(t, linkWriteHash(t, titleEdit), linkWriteHash(t, add))

	changedHead := localized
	changedHead.ExpectedVersion++
	changed, err := content.NewExternalLinkTitleEdit(commandID, changedHead, title)
	require.NoError(t, err)
	assert.NotEqual(t, linkWriteHash(t, titleEdit), linkWriteHash(t, changed))
}

func TestExternalLinkWriteCommandsRejectInvalidScopesAndPayloads(t *testing.T) {
	t.Parallel()

	commandID, base, _ := tagWriteFixture(t)
	target := content.ExternalLinkRestoreTarget{
		LinkID: base.TagID, Locale: locale.English, ExpectedRevisionID: base.ExpectedRevisionID, ExpectedVersion: 1,
	}
	url, err := content.NewExternalLinkTarget("https://example.com/")
	require.NoError(t, err)
	title, err := content.NewExternalLinkTranslation(locale.Ukrainian, "Назва")
	require.NoError(t, err)

	_, err = content.NewExternalLinkTargetEdit(commandID, target, url)
	require.Error(t, err)
	_, err = content.NewExternalLinkRetire(commandID, target)
	require.Error(t, err)
	_, err = content.NewExternalLinkTitleEdit(commandID, target, title)
	require.Error(t, err)

	target.Locale = ""
	_, err = content.NewExternalLinkTargetEdit(commandID, target, content.ExternalLinkTarget{})
	require.Error(t, err)

	target.ExpectedVersion = 0
	_, err = content.NewExternalLinkRetire(commandID, target)
	require.Error(t, err)
	_, err = content.NewExternalLinkLocaleAdd(commandID, target.LinkID, content.ExternalLinkTranslation{})
	require.Error(t, err)
	_, err = (content.ExternalLinkWrite{}).Fingerprint()
	require.Error(t, err)
}

func linkWriteHash(t *testing.T, command content.ExternalLinkWrite) [32]byte {
	t.Helper()

	hash, err := command.Fingerprint()
	require.NoError(t, err)

	return hash
}
