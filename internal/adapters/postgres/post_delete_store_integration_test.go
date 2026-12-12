//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostDeleteStoreChecksCompleteStateAndReplays(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	first := publishUnpublishFixture(ctx, t, owner, english)
	second := publishUnpublishFixture(ctx, t, owner, ukrainian)

	_, err := owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = $1", ukrainian.Locale)
	require.NoError(t, err)

	state := testDeletePostState(t, english, first)
	state.Locales = append(state.Locales, content.PostDeletionLocale{
		Locale: locale.Ukrainian, DraftRevisionID: restoreStoreFixtureID(t, ukrainian.ExpectedLocaleRevisionID),
		PublishedRevisionID: restoreStoreFixtureID(t, second.PublishedRevisionID),
	})
	current, err := state.Token()
	require.NoError(t, err)

	reader := postgres.NewPostEditorReader(fixture.connection)
	observed, found, err := reader.FindPostDeletionToken(ctx, state.PostID)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, current, observed)

	partial := state
	partial.Locales = partial.Locales[:1]
	outdated, err := partial.Token()
	require.NoError(t, err)

	assertDeleteStoreCommand(ctx, t, fixture, state, current, outdated)
}

func assertDeleteStoreCommand(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, state content.PostDeletionState,
	current, outdated content.PostDeletionToken,
) {
	t.Helper()

	service, scope := testPostDeleteService(ctx, t, fixture)
	key := sharedFixtureCommandID(t)
	stale, err := content.NewPostDelete(key, state.PostID, outdated)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, stale)
	require.ErrorIs(t, err, application.ErrPostDraftStale)

	valid, err := content.NewPostDelete(key, state.PostID, current)
	require.NoError(t, err)
	receipt, err := service.Apply(ctx, scope, valid)
	require.NoError(t, err)
	require.Equal(t, state.PostID, receipt.PostID)
	require.False(t, receipt.DeletedAt.IsZero())

	repeat, err := service.Apply(ctx, scope, valid)
	require.NoError(t, err)
	require.Equal(t, receipt, repeat)

	_, err = service.Apply(ctx, scope, stale)
	require.ErrorIs(t, err, application.ErrCommandConflict)
}

func TestPostDeleteStoreReturnsTypedReferenceConflict(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	published := publishUnpublishFixture(ctx, t, owner, input)

	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	_, revision := insertPostRevisionWithReferences(t, transaction, 1)
	_, err = transaction.Exec(ctx, addReferenceToPostSQL, input.PostID, revision)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(ctx))

	state := testDeletePostState(t, input, published)
	token, err := state.Token()
	require.NoError(t, err)
	command, err := content.NewPostDelete(sharedFixtureCommandID(t), state.PostID, token)
	require.NoError(t, err)

	service, scope := testPostDeleteService(ctx, t, fixture)
	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostDeleteReferenced)
	require.Zero(t, receipt)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")
}

func testPostDeleteService(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.PostDeleteService, *application.AuthScope) {
	t.Helper()

	_, scope := newPostCreationServiceFixture(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostDeleteService(postgres.NewPostDeleteStore(pool))
	require.NoError(t, err)

	return service, scope
}

func testDeletePostState(
	t *testing.T, input sqlgen.PublishPostPointersParams, published sqlgen.PublishPostPointersRow,
) content.PostDeletionState {
	t.Helper()

	return content.PostDeletionState{
		PostID:                    restoreStoreFixtureID(t, input.PostID),
		SharedDraftRevisionID:     restoreStoreFixtureID(t, input.ExpectedSharedRevisionID),
		SharedPublishedRevisionID: restoreStoreFixtureID(t, published.PublishedGlobalRevisionID),
		Locales: []content.PostDeletionLocale{{
			Locale:              locale.English,
			DraftRevisionID:     restoreStoreFixtureID(t, input.ExpectedLocaleRevisionID),
			PublishedRevisionID: restoreStoreFixtureID(t, published.PublishedRevisionID),
		}},
	}
}
