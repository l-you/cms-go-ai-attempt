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

func TestTagIdentifierPreservesLegacyASCIIAndCase(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"Go_18", "go_18", "_", "42"} {
		id, err := content.NewTagIdentifier(raw)
		require.NoError(t, err)
		assert.Equal(t, raw, id.String())
	}

	for _, raw := range []string{"", " go", "go-lang", "Go!", "тег", "go\n", "go\x00"} {
		_, err := content.NewTagIdentifier(raw)
		require.Error(t, err)
	}
}

func TestTagTranslationValidatesExactLocaleAndRequiredText(t *testing.T) {
	t.Parallel()

	const title = "  Позначка 🚀  "

	value, err := content.NewTagTranslation(locale.Ukrainian, title)
	require.NoError(t, err)
	assert.Equal(t, title, value.Title())
	assert.Equal(t, locale.Ukrainian, value.Locale())

	for _, invalid := range []string{"", " \t\n\u00a0", "null\x00", "\xff"} {
		_, err := content.NewTagTranslation(locale.Ukrainian, invalid)
		require.Error(t, err)
	}

	_, err = content.NewTagTranslation(locale.Code("uk"), title)
	require.Error(t, err)
}

func TestTagCreationFingerprintPreservesCaseAndExplicitLocale(t *testing.T) {
	t.Parallel()

	command := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	retry := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000002")
	digest := tagCreationFingerprint(t, command, "Go_18", locale.English)
	assert.Equal(t, "c049d55cc1afff3961d25b3b9e3cdb61a8d6a6923c742d5e6fcd1f79a5bd6f5c", hex.EncodeToString(digest[:]))
	assert.Equal(t, digest, tagCreationFingerprint(t, retry, "Go_18", locale.English))
	assert.NotEqual(t, digest, tagCreationFingerprint(t, command, "go_18", locale.English))
	assert.NotEqual(t, digest, tagCreationFingerprint(t, command, "Go_18", locale.Ukrainian))
}

func tagCreationFingerprint(t *testing.T, command identifier.ID, name string, code locale.Code) [32]byte {
	t.Helper()

	tag, err := content.NewTagIdentifier(name)
	require.NoError(t, err)
	translation, err := content.NewTagTranslation(code, "Language")
	require.NoError(t, err)
	request, err := content.NewTagCreation(command, tag, translation)
	require.NoError(t, err)
	digest, err := request.Fingerprint()
	require.NoError(t, err)

	return digest
}

func TestTagCreationRejectsUnconstructedValues(t *testing.T) {
	t.Parallel()

	command := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	tag, err := content.NewTagIdentifier("valid")
	require.NoError(t, err)
	translation, err := content.NewTagTranslation(locale.English, "Valid")
	require.NoError(t, err)
	_, err = content.NewTagCreation(identifier.ID{}, tag, translation)
	require.Error(t, err)
	_, err = content.NewTagCreation(command, content.TagIdentifier{}, translation)
	require.Error(t, err)
	_, err = content.NewTagCreation(command, tag, content.TagTranslation{})
	require.Error(t, err)
	_, err = (content.TagCreation{}).Fingerprint()
	require.Error(t, err)
}
