package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestUnpublishPostFingerprintBindsPublishedScope(t *testing.T) {
	t.Parallel()

	post := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000051")
	shared := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000052")
	localized := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000053")
	target := content.PostUnpublishTarget{
		PostID: post, SharedRevisionID: shared, LocaleRevisionID: localized, Locale: locale.English,
	}
	command, err := content.NewPostUnpublish(post, target)
	require.NoError(t, err)
	base, err := command.Fingerprint()
	require.NoError(t, err)

	replayed, err := content.NewPostUnpublish(shared, target)
	require.NoError(t, err)
	same, err := replayed.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, base, same)

	for _, change := range []func(*content.PostUnpublishTarget){
		func(value *content.PostUnpublishTarget) { value.PostID = shared },
		func(value *content.PostUnpublishTarget) { value.SharedRevisionID = localized },
		func(value *content.PostUnpublishTarget) { value.LocaleRevisionID = shared },
		func(value *content.PostUnpublishTarget) { value.Locale = locale.Ukrainian },
	} {
		changed := target
		change(&changed)

		other, err := content.NewPostUnpublish(post, changed)
		require.NoError(t, err)
		digest, err := other.Fingerprint()
		require.NoError(t, err)
		require.NotEqual(t, base, digest)
	}

	publication, err := content.NewPostPublish(post, content.PostPublishTarget{
		PostID: post, SharedRevisionID: shared, LocaleRevisionID: localized,
		Locale: target.Locale, Mode: content.PublishLocaleOnly,
	})
	require.NoError(t, err)
	publicationDigest, err := publication.Fingerprint()
	require.NoError(t, err)
	require.NotEqual(t, base, publicationDigest)

	target.Locale = ""
	_, err = content.NewPostUnpublish(post, target)
	require.ErrorIs(t, err, content.ErrPostUnpublish)
}
