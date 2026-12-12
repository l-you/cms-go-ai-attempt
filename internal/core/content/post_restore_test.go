package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostRestoreFingerprintBindsScopeAndSource(t *testing.T) {
	t.Parallel()

	post := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000081")
	head := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000082")
	source := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000083")
	target := content.PostRestoreTarget{
		PostID: post, ExpectedRevisionID: head, SourceRevisionID: source, Locale: locale.English,
	}
	command, err := content.NewPostRestore(post, target)
	require.NoError(t, err)
	fingerprint, err := command.Fingerprint()
	require.NoError(t, err)

	retry, err := content.NewPostRestore(head, target)
	require.NoError(t, err)
	same, err := retry.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, fingerprint, same)

	for _, change := range []func(*content.PostRestoreTarget){
		func(value *content.PostRestoreTarget) { value.PostID = head },
		func(value *content.PostRestoreTarget) { value.ExpectedRevisionID = post },
		func(value *content.PostRestoreTarget) { value.SourceRevisionID = post },
		func(value *content.PostRestoreTarget) { value.Locale = "" },
		func(value *content.PostRestoreTarget) { value.Locale = locale.Ukrainian },
	} {
		next := target
		change(&next)

		revised, err := content.NewPostRestore(post, next)
		require.NoError(t, err)
		other, err := revised.Fingerprint()
		require.NoError(t, err)
		require.NotEqual(t, fingerprint, other)
	}

	target.Locale = "unknown"
	_, err = content.NewPostRestore(post, target)
	require.ErrorIs(t, err, content.ErrPostRestore)
}
