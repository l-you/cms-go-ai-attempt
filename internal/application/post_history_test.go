package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type postHistoryReadFixture struct {
	entries []application.PostHistoryEntry
	calls   int
	before  int64
	limit   int32
}

func (store *postHistoryReadFixture) ListPostHistory(
	_ context.Context, _ application.PostHistoryScope, before int64, limit int32,
) ([]application.PostHistoryEntry, error) {
	store.calls++
	store.before, store.limit = before, limit

	if before != 0 {
		return store.entries[1:], nil
	}

	return store.entries, nil
}

func (store *postHistoryReadFixture) FindPostHistorySnapshot(
	_ context.Context, _ application.PostHistoryScope, _ identifier.ID,
) (application.PostHistorySnapshot, bool, error) {
	store.calls++

	var absent application.PostHistorySnapshot

	return absent, false, nil
}

func TestPostHistoryCursorRequiresMatchingPostAndLocale(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	authorization := fixtureScope(ctx, t, newAuthFixture(t, identity.Editor, true))
	scope := application.PostHistoryScope{PostID: newHistoryTestID(t), Locale: locale.English}
	store := newPostHistoryReadFixture(t)
	service := application.NewPostHistory(store)

	page, err := service.List(ctx, authorization, scope, 1, nil)
	require.NoError(t, err)
	require.Len(t, page.Entries, 1)
	require.True(t, page.HasNextPage)
	require.NotNil(t, page.EndCursor)
	require.EqualValues(t, 2, store.limit)

	page, err = service.List(ctx, authorization, scope, 1, page.EndCursor)
	require.NoError(t, err)
	require.Len(t, page.Entries, 1)
	require.False(t, page.HasNextPage)
	require.EqualValues(t, 8, store.before)
	require.EqualValues(t, 4, page.Entries[0].Head.Version)
	assertPostHistoryCursorScope(ctx, t, service, authorization, scope, page.EndCursor)
	require.Equal(t, 2, store.calls)
}

func assertPostHistoryCursorScope(
	ctx context.Context, t *testing.T, service *application.PostHistory, authorization application.Authorization,
	scope application.PostHistoryScope, cursor *string,
) {
	t.Helper()

	require.NotNil(t, cursor)

	for _, alternative := range []application.PostHistoryScope{
		{PostID: scope.PostID, Locale: ""},
		{PostID: scope.PostID, Locale: locale.Ukrainian},
		{PostID: newHistoryTestID(t), Locale: scope.Locale},
	} {
		_, err := service.List(ctx, authorization, alternative, 1, cursor)
		require.ErrorIs(t, err, application.ErrInvalidPostHistoryRequest)
	}

	padded := *cursor + "="
	_, err := service.List(ctx, authorization, scope, 1, &padded)
	require.ErrorIs(t, err, application.ErrInvalidPostHistoryRequest)
}

func TestPostHistoryRequiresEditorialAuthority(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	scope := application.PostHistoryScope{PostID: newHistoryTestID(t), Locale: locale.English}
	store := newPostHistoryReadFixture(t)
	service := application.NewPostHistory(store)
	inactive := fixtureScope(ctx, t, newAuthFixture(t, identity.Editor, false))

	_, err := service.List(ctx, inactive, scope, 1, nil)
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	_, _, err = service.Snapshot(ctx, inactive, scope, newHistoryTestID(t))
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	require.Zero(t, store.calls)
}

func newPostHistoryReadFixture(t *testing.T) *postHistoryReadFixture {
	t.Helper()

	var first, second application.PostHistoryEntry

	first.Head = application.MetadataHead{RevisionID: newHistoryTestID(t), Version: 8}
	second.Head = application.MetadataHead{RevisionID: newHistoryTestID(t), Version: 4}

	return &postHistoryReadFixture{entries: []application.PostHistoryEntry{first, second}, calls: 0, before: 0, limit: 0}
}

func newHistoryTestID(t *testing.T) identifier.ID {
	t.Helper()

	id, err := identifier.NewV7(time.Now())
	require.NoError(t, err)

	return id
}
