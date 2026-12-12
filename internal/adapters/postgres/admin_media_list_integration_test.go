//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAdminMediaListPaginatesExactLocale(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	firstID := seedMediaTextSubject(t, owner)
	secondID := seedMediaWithoutPostReference(t, owner, firstID)
	appendMediaText(t, owner, firstID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, auth := authorCreationStore(ctx, t, fixture)
	service := application.NewAdminMedia(postgres.NewAdminMediaReader(fixture.connection))
	first, err := service.List(ctx, auth, locale.Ukrainian, 1, nil)
	require.NoError(t, err)
	require.Len(t, first.Entries, 1)
	require.True(t, first.HasNextPage)
	require.Equal(t, firstID, first.Entries[0].ID.String())
	require.Equal(t, fixtureMediaAlt, *first.Entries[0].Alt)
	require.Equal(t, "fixture.png", first.Entries[0].Filename)

	second, err := service.List(ctx, auth, locale.Ukrainian, 1, first.EndCursor)
	require.NoError(t, err)
	require.Len(t, second.Entries, 1)
	require.False(t, second.HasNextPage)
	require.Equal(t, secondID, second.Entries[0].ID.String())
	require.Nil(t, second.Entries[0].Alt)

	_, err = service.List(ctx, auth, locale.English, 1, first.EndCursor)
	require.ErrorIs(t, err, application.ErrInvalidMediaListPage)
	english, err := service.List(ctx, auth, locale.English, 1, nil)
	require.NoError(t, err)
	require.Nil(t, english.Entries[0].Alt)

	_, err = owner.Exec(ctx, deleteMediaFixtureSQL, secondID)
	require.NoError(t, err)
	remaining, err := service.List(ctx, auth, locale.Ukrainian, 10, nil)
	require.NoError(t, err)
	require.Len(t, remaining.Entries, 1)

	_, err = service.List(ctx, auth, locale.Ukrainian, 101, nil)
	require.ErrorIs(t, err, application.ErrInvalidMediaListPage)
}
