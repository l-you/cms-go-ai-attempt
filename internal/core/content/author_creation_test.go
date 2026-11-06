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

func TestAuthorCreationFingerprintUsesNormalizedFields(t *testing.T) {
	t.Parallel()

	user := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	command := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000002")
	retryCommand := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000003")
	profile, err := content.NewAuthorProfile("Ada!", user, identifier.ID{})
	require.NoError(t, err)
	normalized, err := content.NewAuthorProfile("ada", user, identifier.ID{})
	require.NoError(t, err)
	translation, err := content.NewAuthorTranslation(locale.English, "Ada", nil)
	require.NoError(t, err)

	first := authorCreationFingerprint(t, command, profile, translation)
	assert.Equal(t, "a6d9e4a7fc2b6b4ca69e6376f9ce460556f43876500e44d210027b098cf4c4a5", hex.EncodeToString(first[:]))
	assert.Equal(t, first, authorCreationFingerprint(t, retryCommand, normalized, translation))

	empty := ""
	explicit, err := content.NewAuthorTranslation(locale.English, "Ada", &empty)
	require.NoError(t, err)
	assert.NotEqual(t, first, authorCreationFingerprint(t, command, profile, explicit))

	otherLocale, err := content.NewAuthorTranslation(locale.Ukrainian, "Ada", nil)
	require.NoError(t, err)
	assert.NotEqual(t, first, authorCreationFingerprint(t, command, profile, otherLocale))

	withAvatar, err := content.NewAuthorProfile("ada", user, retryCommand)
	require.NoError(t, err)
	assert.NotEqual(t, first, authorCreationFingerprint(t, command, withAvatar, translation))
}

func TestAuthorCreationRejectsUnconstructedValues(t *testing.T) {
	t.Parallel()

	var request content.AuthorCreation

	_, err := request.Fingerprint()
	require.Error(t, err)

	_, err = content.NewAuthorCreation(identifier.ID{}, content.AuthorProfile{}, content.AuthorTranslation{})
	require.Error(t, err)
}

func authorCreationFingerprint(
	t *testing.T, command identifier.ID, profile content.AuthorProfile, translation content.AuthorTranslation,
) [32]byte {
	t.Helper()

	request, err := content.NewAuthorCreation(command, profile, translation)
	require.NoError(t, err)
	assert.Equal(t, command, request.CommandID())
	assert.Equal(t, profile, request.Profile())
	assert.Equal(t, translation, request.Translation())

	fingerprint, err := request.Fingerprint()
	require.NoError(t, err)

	return fingerprint
}
