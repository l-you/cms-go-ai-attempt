package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPublishPostFingerprint(t *testing.T) {
	t.Parallel()

	post := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000041")
	shared := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000042")
	localized := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000043")
	target := content.PostPublishTarget{
		PostID: post, SharedRevisionID: shared, LocaleRevisionID: localized,
		Locale: locale.English, Mode: content.PublishLocaleAndShared,
	}
	command, err := content.NewPostPublish(post, target)
	require.NoError(t, err)
	digest, err := command.Fingerprint()
	require.NoError(t, err)

	replayed, err := content.NewPostPublish(shared, target)
	require.NoError(t, err)
	same, err := replayed.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, digest, same)

	for _, change := range []func(*content.PostPublishTarget){
		func(value *content.PostPublishTarget) { value.PostID = shared },
		func(value *content.PostPublishTarget) { value.SharedRevisionID = localized },
		func(value *content.PostPublishTarget) { value.LocaleRevisionID = shared },
		func(value *content.PostPublishTarget) { value.Locale = locale.Ukrainian },
		func(value *content.PostPublishTarget) { value.Mode = content.PublishLocaleOnly },
	} {
		revised := target
		change(&revised)

		updated, err := content.NewPostPublish(post, revised)
		require.NoError(t, err)
		other, err := updated.Fingerprint()
		require.NoError(t, err)
		require.NotEqual(t, digest, other)
	}

	target.Mode = 0
	_, err = content.NewPostPublish(post, target)
	require.ErrorIs(t, err, content.ErrPostPublish)
}
