package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostCreationFingerprintAndOwnership(t *testing.T) {
	t.Parallel()

	first := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000031")
	second := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000032")
	translation, err := content.NewPostTranslation(locale.English, "", "Initial draft")
	require.NoError(t, err)

	var input content.PostCreationInput

	input.Translation, input.Slug = translation, "Draft Slug!"
	input.AuthorIDs = []identifier.ID{first, second}

	command, err := content.NewPostCreation(first, input)
	require.NoError(t, err)
	require.Equal(t, "draft-slug", command.Input().Slug)

	digest, err := command.Fingerprint()
	require.NoError(t, err)

	input.Slug = "draft-slug"
	retry, err := content.NewPostCreation(second, input)
	require.NoError(t, err)
	retryHash, err := retry.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, digest, retryHash)

	input.AuthorIDs[0], input.AuthorIDs[1] = second, first
	command.Input().AuthorIDs[0] = second
	require.Equal(t, []identifier.ID{first, second}, command.Input().AuthorIDs)

	reordered, err := content.NewPostCreation(first, input)
	require.NoError(t, err)
	reorderedHash, err := reordered.Fingerprint()
	require.NoError(t, err)
	require.NotEqual(t, digest, reorderedHash)

	assertPostCreationTagOrder(t, input, first, second)

	input.AuthorIDs = []identifier.ID{first, first}
	_, err = content.NewPostCreation(first, input)
	require.ErrorIs(t, err, content.ErrPostCreation)

	input.AuthorIDs = nil
	_, err = content.NewPostCreation(first, input)
	require.ErrorIs(t, err, content.ErrPostCreation)
}

func assertPostCreationTagOrder(t *testing.T, input content.PostCreationInput, first, second identifier.ID) {
	t.Helper()

	input.AuthorIDs = []identifier.ID{first, second}
	input.TagIDs = []identifier.ID{first, second}
	withTags, err := content.NewPostCreation(first, input)
	require.NoError(t, err)

	input.TagIDs = []identifier.ID{second, first}
	swappedTags, err := content.NewPostCreation(first, input)
	require.NoError(t, err)

	withTagsHash, err := withTags.Fingerprint()
	require.NoError(t, err)
	swappedTagsHash, err := swappedTags.Fingerprint()
	require.NoError(t, err)
	require.NotEqual(t, withTagsHash, swappedTagsHash)
}
