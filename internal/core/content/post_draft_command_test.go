package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostDraftCommandFingerprint(t *testing.T) {
	t.Parallel()

	first := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000021")
	second := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000022")
	third := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000023")
	translation, err := content.NewPostTranslation(locale.English, "Heading", "Draft text")
	require.NoError(t, err)

	var input content.PostDraftInput

	input.PostID, input.ExpectedRevisionID = first, second
	input.Translation, input.Slug, input.SaveKind = translation, "Draft Slug!", content.PostDraftManual
	command, err := content.NewPostDraftCommand(third, input)
	require.NoError(t, err)
	require.Equal(t, "draft-slug", command.Input().Slug)

	digest, err := command.Fingerprint()
	require.NoError(t, err)

	input.Slug = "draft-slug"
	retry, err := content.NewPostDraftCommand(second, input)
	require.NoError(t, err)

	retryDigest, err := retry.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, digest, retryDigest)

	otherLocale, err := content.NewPostTranslation(locale.Ukrainian, "Heading", "Draft text")
	require.NoError(t, err)

	otherText, err := content.NewPostTranslation(locale.English, "Heading", "Draft text ")
	require.NoError(t, err)

	for _, changed := range []func(*content.PostDraftInput){
		func(value *content.PostDraftInput) { value.Translation = otherLocale },
		func(value *content.PostDraftInput) { value.Translation = otherText },
		func(value *content.PostDraftInput) { value.ExpectedRevisionID = third },
		func(value *content.PostDraftInput) { value.PostID = third },
		func(value *content.PostDraftInput) { value.SaveKind = content.PostDraftAutosave },
		func(value *content.PostDraftInput) { value.Slug = "different" },
		func(value *content.PostDraftInput) { value.SEOTitle = "SEO title" },
		func(value *content.PostDraftInput) { value.SEODescription = "SEO description" },
		func(value *content.PostDraftInput) { value.SEOMediaID = third },
	} {
		updated := input
		changed(&updated)

		request, err := content.NewPostDraftCommand(second, updated)
		require.NoError(t, err)

		updatedDigest, err := request.Fingerprint()
		require.NoError(t, err)
		require.NotEqual(t, digest, updatedDigest)
	}
}

func TestPostDraftCommandRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	draftID := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000024")
	translation, err := content.NewPostTranslation(locale.English, "", "Body")
	require.NoError(t, err)

	var input content.PostDraftInput

	input.PostID, input.ExpectedRevisionID = draftID, draftID
	input.Translation, input.SaveKind = translation, content.PostDraftManual

	for _, invalid := range []string{"", "!!!", "draft\x00slug"} {
		input.Slug = invalid
		_, err := content.NewPostDraftCommand(draftID, input)
		require.ErrorIs(t, err, content.ErrPostDraftCommand)
	}

	var zero content.PostDraftCommand

	_, err = zero.Fingerprint()
	require.ErrorIs(t, err, content.ErrPostDraftCommand)
}
