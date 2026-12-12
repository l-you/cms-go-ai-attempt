package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostWideUnpublishUsesCanonicalImmutableObservedSet(t *testing.T) {
	t.Parallel()

	post, shared, german, ukrainian := wideUnpublishFixture(t)
	germanHead := content.PublishedLocaleHead{Locale: locale.German, RevisionID: german}
	ukrainianHead := content.PublishedLocaleHead{Locale: locale.Ukrainian, RevisionID: ukrainian}
	supplied := []content.PublishedLocaleHead{ukrainianHead, germanHead}

	command, err := content.NewPostWideUnpublish(post, post, shared, supplied)
	require.NoError(t, err)
	require.Equal(t, post, command.CommandID())
	require.Equal(t, post, command.PostID())
	require.Equal(t, shared, command.SharedRevisionID())
	require.Equal(t, []content.PublishedLocaleHead{germanHead, ukrainianHead}, command.ObservedLocales())

	original, err := command.Fingerprint()
	require.NoError(t, err)

	supplied[0] = germanHead
	returned := command.ObservedLocales()
	returned[0] = ukrainianHead
	require.Equal(t, []content.PublishedLocaleHead{germanHead, ukrainianHead}, command.ObservedLocales())

	retry, err := content.NewPostWideUnpublish(
		shared, post, shared, []content.PublishedLocaleHead{germanHead, ukrainianHead},
	)
	require.NoError(t, err)
	reordered, err := retry.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, original, reordered)

	smaller, err := content.NewPostWideUnpublish(post, post, shared, []content.PublishedLocaleHead{germanHead})
	require.NoError(t, err)
	partial, err := smaller.Fingerprint()
	require.NoError(t, err)
	require.NotEqual(t, original, partial)
}

func TestPostWideUnpublishRejectsMissingDuplicateAndInvalidLocaleHeads(t *testing.T) {
	t.Parallel()

	post, shared, german, ukrainian := wideUnpublishFixture(t)
	germanHead := content.PublishedLocaleHead{Locale: locale.German, RevisionID: german}
	repeated := content.PublishedLocaleHead{Locale: locale.German, RevisionID: ukrainian}
	unknown := content.PublishedLocaleHead{Locale: "en", RevisionID: ukrainian}
	unversioned := content.PublishedLocaleHead{Locale: locale.English, RevisionID: identifier.ID{}}

	for _, observed := range [][]content.PublishedLocaleHead{nil, {germanHead, repeated}, {unknown}, {unversioned}} {
		_, err := content.NewPostWideUnpublish(post, post, shared, observed)
		require.ErrorIs(t, err, content.ErrPostWideUnpublish)
	}
}

func wideUnpublishFixture(t *testing.T) (identifier.ID, identifier.ID, identifier.ID, identifier.ID) {
	t.Helper()

	return cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000071"),
		cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000072"),
		cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000073"),
		cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000074")
}
