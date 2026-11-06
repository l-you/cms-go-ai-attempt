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

func TestAuthorTranslationCommandFingerprint(t *testing.T) {
	t.Parallel()

	target, commandID, sourceID := translationCommandFixture(t)
	translation := authorCommandTranslation(t, locale.English, "Marta", nil)
	edit, err := content.NewAuthorTranslationEdit(commandID, target, translation)
	require.NoError(t, err)
	assert.Equal(t, content.AuthorTranslationEdit, edit.Action())
	assert.Equal(t, target, edit.Target())
	assert.Equal(t, commandID, edit.CommandID())
	assert.Equal(t, translation, edit.Translation())
	assert.False(t, edit.SourceRevisionID().Valid())

	original := translationCommandFingerprint(t, edit)
	assert.Equal(t, "b426af91bccdd86da9ac8b2da2b77821ed4306a9c386555868cb158ba9e29eb9", hex.EncodeToString(original[:]))

	retry, err := content.NewAuthorTranslationEdit(sourceID, target, translation)
	require.NoError(t, err)
	assert.Equal(t, original, translationCommandFingerprint(t, retry))

	empty := ""
	changedText := authorCommandTranslation(t, locale.English, "Marta", &empty)
	changed, err := content.NewAuthorTranslationEdit(commandID, target, changedText)
	require.NoError(t, err)
	assert.NotEqual(t, original, translationCommandFingerprint(t, changed))

	nextHead := target
	nextHead.ExpectedVersion++
	changed, err = content.NewAuthorTranslationEdit(commandID, nextHead, translation)
	require.NoError(t, err)
	assert.NotEqual(t, original, translationCommandFingerprint(t, changed))

	nextHead = target
	nextHead.ExpectedRevisionID = sourceID
	changed, err = content.NewAuthorTranslationEdit(commandID, nextHead, translation)
	require.NoError(t, err)
	assert.NotEqual(t, original, translationCommandFingerprint(t, changed))
}

func TestAuthorTranslationCommandRestoreFingerprint(t *testing.T) {
	t.Parallel()

	target, commandID, sourceID := translationCommandFixture(t)
	restore, err := content.NewAuthorTranslationRestore(commandID, target, sourceID)
	require.NoError(t, err)
	assert.Equal(t, content.AuthorTranslationRestore, restore.Action())
	assert.Equal(t, sourceID, restore.SourceRevisionID())

	fingerprint := translationCommandFingerprint(t, restore)
	assert.Equal(t, "bd9db1bca3cd2474d555e8ae729a05077c67362f940a4e22af9db7c27767b1d8", hex.EncodeToString(fingerprint[:]))

	otherSource, err := content.NewAuthorTranslationRestore(commandID, target, target.ExpectedRevisionID)
	require.NoError(t, err)
	assert.NotEqual(t, fingerprint, translationCommandFingerprint(t, otherSource))

	target.Locale = locale.Ukrainian
	otherLocale, err := content.NewAuthorTranslationRestore(commandID, target, sourceID)
	require.NoError(t, err)
	assert.NotEqual(t, fingerprint, translationCommandFingerprint(t, otherLocale))

	target.AuthorID = sourceID
	otherAuthor, err := content.NewAuthorTranslationRestore(commandID, target, sourceID)
	require.NoError(t, err)
	assert.NotEqual(t, translationCommandFingerprint(t, otherLocale), translationCommandFingerprint(t, otherAuthor))
}

func TestAuthorTranslationCommandRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	target, commandID, sourceID := translationCommandFixture(t)
	badID := cmsAuthorID(t, "e04d19b6-43f1-4ab2-b138-c6eae7d469df")
	invalidAuthor, invalidRevision, invalidVersion, invalidLocale := target, target, target, target
	invalidAuthor.AuthorID = badID
	invalidRevision.ExpectedRevisionID = badID
	invalidVersion.ExpectedVersion = 0
	invalidLocale.Locale = locale.Code("fr")

	invalidTargets := []content.AuthorTranslationTarget{invalidAuthor, invalidRevision, invalidVersion, invalidLocale}
	for _, invalid := range invalidTargets {
		_, err := content.NewAuthorTranslationRestore(commandID, invalid, sourceID)
		require.Error(t, err)
	}

	var (
		emptyID      identifier.ID
		emptyCommand content.AuthorTranslationCommand
	)

	_, err := content.NewAuthorTranslationRestore(emptyID, target, sourceID)
	require.Error(t, err)
	_, err = content.NewAuthorTranslationRestore(commandID, target, badID)
	require.Error(t, err)
	_, err = emptyCommand.Fingerprint()
	require.Error(t, err)

	wrongLocale := authorCommandTranslation(t, locale.Ukrainian, "Марта", nil)
	_, err = content.NewAuthorTranslationEdit(commandID, target, wrongLocale)
	require.Error(t, err)
}

func translationCommandFixture(t *testing.T) (content.AuthorTranslationTarget, identifier.ID, identifier.ID) {
	t.Helper()

	target := content.AuthorTranslationTarget{
		AuthorID:           cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000011"),
		Locale:             locale.English,
		ExpectedRevisionID: cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000012"),
		ExpectedVersion:    1,
	}

	return target, cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000013"),
		cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000014")
}

func authorCommandTranslation(t *testing.T, code locale.Code, name string, bio *string) content.AuthorTranslation {
	t.Helper()

	translation, err := content.NewAuthorTranslation(code, name, bio)
	require.NoError(t, err)

	return translation
}

func translationCommandFingerprint(t *testing.T, request content.AuthorTranslationCommand) [32]byte {
	t.Helper()

	fingerprint, err := request.Fingerprint()
	require.NoError(t, err)

	return fingerprint
}

func TestAuthorTranslationAddFingerprintsExpectedAbsence(t *testing.T) {
	t.Parallel()

	target, commandID, sourceID := translationCommandFixture(t)
	text := authorCommandTranslation(t, locale.English, "Marta", nil)
	add, err := content.NewAuthorTranslationAdd(commandID, target.AuthorID, text)
	require.NoError(t, err)
	assert.Equal(t, content.AuthorTranslationAdd, add.Action())
	assert.Equal(t, target.AuthorID, add.Target().AuthorID)
	assert.Equal(t, target.Locale, add.Target().Locale)
	assert.Zero(t, add.Target().ExpectedRevisionID)
	assert.Zero(t, add.Target().ExpectedVersion)

	first := translationCommandFingerprint(t, add)
	retry, err := content.NewAuthorTranslationAdd(sourceID, target.AuthorID, text)
	require.NoError(t, err)
	assert.Equal(t, first, translationCommandFingerprint(t, retry))

	edit, err := content.NewAuthorTranslationEdit(commandID, target, text)
	require.NoError(t, err)
	assert.NotEqual(t, first, translationCommandFingerprint(t, edit))

	other := authorCommandTranslation(t, locale.Ukrainian, "Марта", nil)
	add, err = content.NewAuthorTranslationAdd(commandID, target.AuthorID, other)
	require.NoError(t, err)
	assert.NotEqual(t, first, translationCommandFingerprint(t, add))

	var missing identifier.ID

	_, err = content.NewAuthorTranslationAdd(commandID, missing, text)
	require.Error(t, err)
}
