package content_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostDeleteStateBindsEveryDraftAndPublicationHead(t *testing.T) {
	t.Parallel()

	state := postDeleteTestState(t)
	first, err := state.Token()
	require.NoError(t, err)
	require.NotZero(t, first)

	reordered := state
	reordered.Locales = []content.PostDeletionLocale{state.Locales[1], state.Locales[0]}
	equivalent, err := reordered.Token()
	require.NoError(t, err)
	require.Equal(t, first, equivalent)

	for _, alter := range []func(*content.PostDeletionState){
		func(state *content.PostDeletionState) { state.PostID = state.SharedDraftRevisionID },
		func(state *content.PostDeletionState) { state.SharedDraftRevisionID = state.Locales[0].DraftRevisionID },
		func(state *content.PostDeletionState) {
			state.SharedPublishedRevisionID = state.Locales[0].DraftRevisionID
		},
		func(state *content.PostDeletionState) { state.Locales[0].DraftRevisionID = state.SharedDraftRevisionID },
		func(state *content.PostDeletionState) {
			state.Locales[0].PublishedRevisionID = state.SharedDraftRevisionID
		},
		func(state *content.PostDeletionState) { state.Locales = state.Locales[:1] },
	} {
		changed := postDeleteTestState(t)
		alter(&changed)

		token, err := changed.Token()
		require.NoError(t, err)
		require.NotEqual(t, first, token)
	}
}

func TestPostDeleteFingerprintBindsStateWithoutRetryKey(t *testing.T) {
	t.Parallel()

	state := postDeleteTestState(t)
	token, err := state.Token()
	require.NoError(t, err)

	command, err := content.NewPostDelete(state.PostID, state.PostID, token)
	require.NoError(t, err)
	require.Equal(t, state.PostID, command.CommandID())
	require.Equal(t, state.PostID, command.PostID())
	require.Equal(t, token, command.ExpectedState())

	first, err := command.Fingerprint()
	require.NoError(t, err)

	retry, err := content.NewPostDelete(state.SharedDraftRevisionID, state.PostID, token)
	require.NoError(t, err)
	same, err := retry.Fingerprint()
	require.NoError(t, err)
	require.Equal(t, first, same)

	state.Locales = append(state.Locales, state.Locales[0])
	_, err = state.Token()
	require.ErrorIs(t, err, content.ErrPostDelete)
	_, err = content.NewPostDelete(state.PostID, state.PostID, content.PostDeletionToken{})
	require.ErrorIs(t, err, content.ErrPostDelete)
}

func postDeleteTestState(t *testing.T) content.PostDeletionState {
	t.Helper()

	post := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000081")
	shared := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000082")
	english := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000083")
	ukrainian := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000084")

	return content.PostDeletionState{
		PostID: post, SharedDraftRevisionID: shared, SharedPublishedRevisionID: shared,
		Locales: []content.PostDeletionLocale{
			{Locale: locale.English, DraftRevisionID: english, PublishedRevisionID: english},
			{Locale: locale.Ukrainian, DraftRevisionID: ukrainian, PublishedRevisionID: identifier.ID{}},
		},
	}
}
