package content_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorProfile(t *testing.T) {
	t.Parallel()

	user := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	avatar := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000002")
	profile, err := content.NewAuthorProfile("Revo_Tale  Ada! ©", user, avatar)
	require.NoError(t, err)
	assert.Equal(t, "revo_tale--ada-", profile.Slug())
	assert.Equal(t, user, profile.UserID())
	assert.Equal(t, avatar, profile.AvatarID())

	profile, err = content.NewAuthorProfile("ada", user, identifier.ID{})
	require.NoError(t, err)
	assert.Equal(t, identifier.ID{}, profile.AvatarID())
}

func TestAuthorProfileRejectsInvalidFields(t *testing.T) {
	t.Parallel()

	user := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	ory := cmsAuthorID(t, "018aa8f1-0000-4000-8000-000000000002")

	for _, input := range []string{"", "Україна", "x\x00y", "\xff"} {
		_, err := content.NewAuthorProfile(input, user, identifier.ID{})
		require.Error(t, err)
	}

	_, err := content.NewAuthorProfile("ada", identifier.ID{}, identifier.ID{})
	require.Error(t, err)

	_, err = content.NewAuthorProfile("ada", ory, identifier.ID{})
	require.Error(t, err)

	_, err = content.NewAuthorProfile("ada", user, ory)
	require.Error(t, err)
}

func TestAuthorTranslation(t *testing.T) {
	t.Parallel()

	bio := "Життєпис\nіз переносом."
	name := strings.Repeat("🙂", 32)
	translation, err := content.NewAuthorTranslation(locale.Ukrainian, name, &bio)
	require.NoError(t, err)
	assert.Equal(t, locale.Ukrainian, translation.Locale())
	assert.Equal(t, name, translation.Name())

	expected := bio
	bio = "edited outside the value"
	stored, present := translation.Bio()
	assert.Equal(t, expected, stored)
	assert.True(t, present)

	translation, err = content.NewAuthorTranslation(locale.Japanese, "\u82b1", nil)
	require.NoError(t, err)

	stored, present = translation.Bio()
	assert.Empty(t, stored)
	assert.False(t, present)

	empty := ""
	translation, err = content.NewAuthorTranslation(locale.Japanese, "\u82b1", &empty)
	require.NoError(t, err)

	stored, present = translation.Bio()
	assert.Empty(t, stored)
	assert.True(t, present)
}

func TestAuthorTranslationRejectsInvalidFields(t *testing.T) {
	t.Parallel()

	const validName = "Ada"

	tests := []struct {
		code locale.Code
		name string
		bio  string
	}{
		{code: locale.English, name: strings.Repeat("ї", 33), bio: ""},
		{code: locale.English, name: "", bio: ""},
		{code: locale.English, name: " \t ", bio: ""},
		{code: locale.English, name: "a\x00b", bio: ""},
		{code: locale.English, name: "\xff", bio: ""},
		{code: locale.English, name: validName, bio: "a\x00b"},
		{code: locale.English, name: validName, bio: "\xff"},
		{code: locale.Code("en-GB"), name: validName, bio: ""},
	}

	for _, test := range tests {
		_, err := content.NewAuthorTranslation(test.code, test.name, &test.bio)
		require.Error(t, err)
	}
}

func cmsAuthorID(t *testing.T, value string) identifier.ID {
	t.Helper()

	id, err := identifier.Parse(value)
	require.NoError(t, err)

	return id
}
