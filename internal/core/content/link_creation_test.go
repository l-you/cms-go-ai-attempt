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

const linkCreationTitle = "Title"

func TestExternalLinkCreationBindsCanonicalTargetAndExactText(t *testing.T) {
	t.Parallel()

	command := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	retry := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000002")
	request := externalLinkCreationCommand(t, command, linkTestRoot, locale.English, linkCreationTitle)
	digest, err := request.Fingerprint()
	require.NoError(t, err)
	assert.Equal(t, "6e0d1d8ebfa5e801065643f4eb5d64b342062d45eed378c2a3548564784a2156", hex.EncodeToString(digest[:]))
	assert.Equal(t, command, request.CommandID())
	assert.Equal(t, linkTestRoot, request.Target().String())
	assert.Equal(t, locale.English, request.Translation().Locale())
	assert.Equal(t, linkCreationTitle, request.Translation().Title())

	equivalent := externalLinkCreationCommand(t, retry, "HTTPS://EXAMPLE.COM:00443", locale.English, linkCreationTitle)
	equivalentDigest, err := equivalent.Fingerprint()
	require.NoError(t, err)
	assert.Equal(t, digest, equivalentDigest)

	for _, value := range []struct {
		target, title string
		code          locale.Code
	}{
		{target: linkTestRoot, title: linkCreationTitle, code: locale.Ukrainian},
		{target: linkTestRoot, title: " Title ", code: locale.English},
		{target: linkTestRoot, title: "title", code: locale.English},
		{target: linkTestEmptyQuery, title: linkCreationTitle, code: locale.English},
		{target: linkTestEmptyFragment, title: linkCreationTitle, code: locale.English},
		{target: "https://example.com/?b=2&a=1", title: linkCreationTitle, code: locale.English},
	} {
		changed := externalLinkCreationCommand(t, command, value.target, value.code, value.title)
		changedDigest, err := changed.Fingerprint()
		require.NoError(t, err)
		assert.NotEqual(t, digest, changedDigest)
	}
}

func externalLinkCreationCommand(
	t *testing.T, command identifier.ID, raw string, code locale.Code, title string,
) content.ExternalLinkCreation {
	t.Helper()

	target, err := content.NewExternalLinkTarget(raw)
	require.NoError(t, err)
	translation, err := content.NewExternalLinkTranslation(code, title)
	require.NoError(t, err)
	request, err := content.NewExternalLinkCreation(command, target, translation)
	require.NoError(t, err)

	return request
}

func TestExternalLinkCreationRejectsUnconstructedValues(t *testing.T) {
	t.Parallel()

	command := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	target, err := content.NewExternalLinkTarget(linkTestRoot)
	require.NoError(t, err)
	translation, err := content.NewExternalLinkTranslation(locale.English, "Required")
	require.NoError(t, err)

	_, err = content.NewExternalLinkCreation(identifier.ID{}, target, translation)
	require.Error(t, err)
	_, err = content.NewExternalLinkCreation(command, content.ExternalLinkTarget{}, translation)
	require.Error(t, err)
	_, err = content.NewExternalLinkCreation(command, target, content.ExternalLinkTranslation{})
	require.Error(t, err)
	_, err = (content.ExternalLinkCreation{}).Fingerprint()
	require.Error(t, err)
}
