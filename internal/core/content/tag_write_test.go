package content_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteFingerprintsBindScopeActionAndFields(t *testing.T) {
	t.Parallel()

	commandID, target, source := tagWriteFixture(t)
	name, err := content.NewTagIdentifier("Go_18")
	require.NoError(t, err)
	shared, err := content.NewTagIdentifierEdit(commandID, target, name)
	require.NoError(t, err)
	assertTagWriteHash(t, shared, "baadeaceac9d223d0a9d499a0f60ea3f12ade0272b0c2b655b47cbb98ff3e31b")
	assert.Equal(t, name, shared.Identifier())

	retire, err := content.NewTagRetire(commandID, target)
	require.NoError(t, err)
	assertTagWriteHash(t, retire, "81b6c41bc252369fafdda09e7b6b328324a4f473352a42064ee0c5b347fd2131")

	target.Locale = locale.English
	title, err := content.NewTagTranslation(locale.English, "Language")
	require.NoError(t, err)
	edit, err := content.NewTagTitleEdit(commandID, target, title)
	require.NoError(t, err)
	assertTagWriteHash(t, edit, "49097f73c0039c46276a4f48780d1e6080b2c24cdae46e2267020e0e40d92189")
	assert.Equal(t, title, edit.Translation())
	assert.Equal(t, target, edit.Target())

	restore, err := content.NewTagRestore(commandID, target, source)
	require.NoError(t, err)
	assertTagWriteHash(t, restore, "9740165adc8deac41f43cc022c539b67dce5ac82433237c7cc1c03346df8bb35")
	assert.Equal(t, source, restore.SourceRevisionID())

	add, err := content.NewTagLocaleAdd(commandID, target.TagID, title)
	require.NoError(t, err)
	assertTagWriteHash(t, add, "630f2649605433da8be1aa89723d88b9aab86af8575b626e83700fc4447da8a1")
	assert.Zero(t, add.Target().ExpectedVersion)
	assert.Zero(t, add.Target().ExpectedRevisionID)

	retry, err := content.NewTagTitleEdit(source, target, title)
	require.NoError(t, err)
	assert.Equal(t, tagWriteHash(t, edit), tagWriteHash(t, retry))
}

func TestTagWriteRejectsCrossScopeAndUnconstructedInputs(t *testing.T) {
	t.Parallel()

	commandID, target, source := tagWriteFixture(t)
	title, err := content.NewTagTranslation(locale.English, "Language")
	require.NoError(t, err)
	name, err := content.NewTagIdentifier("Go_18")
	require.NoError(t, err)
	_, err = content.NewTagTitleEdit(commandID, target, title)
	require.Error(t, err)

	target.Locale = locale.Ukrainian
	_, err = content.NewTagTitleEdit(commandID, target, title)
	require.Error(t, err)
	_, err = content.NewTagIdentifierEdit(commandID, target, name)
	require.Error(t, err)
	_, err = content.NewTagRetire(commandID, target)
	require.Error(t, err)

	target.Locale = locale.Code("uk")
	_, err = content.NewTagRestore(commandID, target, source)
	require.Error(t, err)

	target.Locale = ""
	target.ExpectedVersion = 0
	_, err = content.NewTagRetire(commandID, target)
	require.Error(t, err)
	_, err = content.NewTagLocaleAdd(identifier.ID{}, target.TagID, title)
	require.Error(t, err)
	_, err = content.NewTagLocaleAdd(commandID, target.TagID, content.TagTranslation{})
	require.Error(t, err)
	_, err = (content.TagWriteCommand{}).Fingerprint()
	require.Error(t, err)
}

func tagWriteFixture(t *testing.T) (identifier.ID, content.TagWriteTarget, identifier.ID) {
	t.Helper()

	commandID := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	target := content.TagWriteTarget{
		TagID: cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000002"), Locale: "",
		ExpectedRevisionID: cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000003"), ExpectedVersion: 7,
	}
	source := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000004")

	return commandID, target, source
}

func assertTagWriteHash(t *testing.T, command content.TagWriteCommand, expected string) {
	t.Helper()

	digest := tagWriteHash(t, command)
	assert.Equal(t, expected, hex.EncodeToString(digest[:]))
}

func tagWriteHash(t *testing.T, command content.TagWriteCommand) [32]byte {
	t.Helper()

	digest, err := command.Fingerprint()
	require.NoError(t, err)

	return digest
}
