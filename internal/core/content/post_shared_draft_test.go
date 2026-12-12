package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestPostSharedDraftFingerprint(t *testing.T) {
	t.Parallel()

	first := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000041")
	second := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000042")
	third := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000043")

	var input content.PostSharedDraftInput

	input.PostID, input.ExpectedRevisionID = first, second
	input.AuthorIDs = []identifier.ID{second, first}
	input.TagIDs = []identifier.ID{third, second}
	command, err := content.NewPostSharedDraft(first, input)
	require.NoError(t, err)
	digest := postSharedDigest(t, command)

	retry, err := content.NewPostSharedDraft(third, input)
	require.NoError(t, err)
	require.Equal(t, digest, postSharedDigest(t, retry))

	for _, update := range []func(*content.PostSharedDraftInput){
		func(value *content.PostSharedDraftInput) { value.PostID = third },
		func(value *content.PostSharedDraftInput) { value.ExpectedRevisionID = third },
		func(value *content.PostSharedDraftInput) { value.AttachmentID = first },
		func(value *content.PostSharedDraftInput) { value.AuthorIDs = []identifier.ID{first, second} },
		func(value *content.PostSharedDraftInput) { value.TagIDs = []identifier.ID{second, third} },
	} {
		updated := input
		update(&updated)

		changed, err := content.NewPostSharedDraft(first, updated)
		require.NoError(t, err)
		require.NotEqual(t, digest, postSharedDigest(t, changed))
	}

	input.AuthorIDs[0] = first
	command.Input().TagIDs[0] = first
	require.Equal(t, digest, postSharedDigest(t, command))

	_, err = content.NewPostSharedDraft(first, input)
	require.ErrorIs(t, err, content.ErrPostSharedDraft)

	input.AuthorIDs = nil
	_, err = content.NewPostSharedDraft(first, input)
	require.ErrorIs(t, err, content.ErrPostSharedDraft)
}

func postSharedDigest(t *testing.T, command content.PostSharedDraft) [32]byte {
	t.Helper()

	digest, err := command.Fingerprint()
	require.NoError(t, err)

	return digest
}
