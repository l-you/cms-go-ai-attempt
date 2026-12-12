//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostWideUnpublishStoreReplaysWithoutWithdrawingLaterPublication(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	first := publishUnpublishFixture(ctx, t, owner, english)
	second := publishUnpublishFixture(ctx, t, owner, ukrainian)

	_, scope := newPostCreationServiceFixture(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostWideUnpublishService(postgres.NewPostWideUnpublishStore(pool))
	require.NoError(t, err)
	post := restoreStoreFixtureID(t, english.PostID)
	shared := restoreStoreFixtureID(t, first.PublishedGlobalRevisionID)
	heads := []content.PublishedLocaleHead{
		{Locale: locale.English, RevisionID: restoreStoreFixtureID(t, first.PublishedRevisionID)},
		{Locale: locale.Ukrainian, RevisionID: restoreStoreFixtureID(t, second.PublishedRevisionID)},
	}
	command, err := content.NewPostWideUnpublish(sharedFixtureCommandID(t), post, shared, heads)
	require.NoError(t, err)

	receipt, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, heads, receipt.Locales)
	require.Equal(t, first.FirstPublishedAt.Time, receipt.FirstPublishedAt)
	assertPostSearchDocumentCount(ctx, t, owner, english.PostID, 0)

	publishUnpublishFixture(ctx, t, owner, english)
	resent, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, receipt, resent)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")

	changed, err := content.NewPostWideUnpublish(command.CommandID(), post, shared, heads[:1])
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	_, err = owner.Exec(ctx, "UPDATE public.cms_users SET active = false WHERE id = $1", acceptanceActorID)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
}
