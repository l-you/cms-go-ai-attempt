//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostHistoryServiceUsesRestrictedReader(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, _ := postPublishReceiptFixture(t)
	_, authorization := newPostCreationServiceFixture(ctx, t, fixture)
	service := application.NewPostHistory(postgres.NewPostHistoryReader(fixture.connection))

	postID, err := identifier.FromBytes(input.PostID.Bytes)
	require.NoError(t, err)
	revisionID, err := identifier.FromBytes(input.ExpectedLocaleRevisionID.Bytes)
	require.NoError(t, err)

	scope := application.PostHistoryScope{PostID: postID, Locale: locale.English}
	page, err := service.List(ctx, authorization, scope, 1, nil)
	require.NoError(t, err)
	require.Len(t, page.Entries, 1)
	require.Equal(t, revisionID, page.Entries[0].Head.RevisionID)
	require.Equal(t, application.PostRevisionHuman, page.Entries[0].Origin)
	require.Equal(t, application.PostRevisionManual, page.Entries[0].SaveKind)
	require.True(t, page.Entries[0].IsCurrentDraft)
	require.False(t, page.Entries[0].IsCurrentPublished)

	assertPostHistoryServiceSnapshot(ctx, t, service, authorization, scope, revisionID)

	sharedID, err := identifier.FromBytes(input.ExpectedSharedRevisionID.Bytes)
	require.NoError(t, err)

	scope.Locale = ""
	shared, found, err := service.Snapshot(ctx, authorization, scope, sharedID)
	require.NoError(t, err)
	require.True(t, found)
	require.Nil(t, shared.Localized)
	require.NotNil(t, shared.Shared)
	require.Len(t, shared.Shared.AuthorIDs, 1)
}

func assertPostHistoryServiceSnapshot(
	ctx context.Context, t *testing.T, service *application.PostHistory, authorization application.Authorization,
	scope application.PostHistoryScope, revisionID identifier.ID,
) {
	t.Helper()

	snapshot, found, err := service.Snapshot(ctx, authorization, scope, revisionID)
	require.NoError(t, err)
	require.True(t, found)
	require.Nil(t, snapshot.Shared)
	require.NotNil(t, snapshot.Localized)
	require.Equal(t, "Initial draft", snapshot.Localized.Markdown)

	scope.Locale = ""
	_, found, err = service.Snapshot(ctx, authorization, scope, revisionID)
	require.NoError(t, err)
	require.False(t, found)
}
