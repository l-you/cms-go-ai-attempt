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

func TestAdminMediaFileReadsOutsideFirstPage(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	firstID := seedMediaTextSubject(t, owner)
	selectedID := seedMediaWithoutPostReference(t, owner, firstID)
	appendMediaText(t, owner, firstID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, auth := authorCreationStore(ctx, t, fixture)
	service := application.NewAdminMedia(postgres.NewAdminMediaReader(fixture.connection))
	page, err := service.List(ctx, auth, locale.Ukrainian, 1, nil)
	require.NoError(t, err)
	require.Equal(t, firstID, page.Entries[0].ID.String())

	selected, found, err := service.File(ctx, auth, mediaFileLookupScope(t, selectedID, locale.Ukrainian))
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, selectedID, selected.ID.String())
	require.Equal(t, "independent.png", selected.Filename)
	require.Nil(t, selected.Alt)
	require.Equal(t, "image/png", selected.MIME)
	require.Positive(t, selected.ByteLength)
	require.Positive(t, selected.Width)
	require.Positive(t, selected.Height)

	translated, found, err := service.File(ctx, auth, mediaFileLookupScope(t, firstID, locale.Ukrainian))
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, fixtureMediaAlt, *translated.Alt)

	untranslated, found, err := service.File(ctx, auth, mediaFileLookupScope(t, firstID, locale.English))
	require.NoError(t, err)
	require.True(t, found)
	require.Nil(t, untranslated.Alt)
}

func TestAdminMediaFileRejectsUnavailableScopes(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	firstID := seedMediaTextSubject(t, owner)
	selectedID := seedMediaWithoutPostReference(t, owner, firstID)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, auth := authorCreationStore(ctx, t, fixture)
	service := application.NewAdminMedia(postgres.NewAdminMediaReader(fixture.connection))

	invalid := application.MediaTextScope{MediaID: identifier.ID{}, Locale: ""}
	_, found, err := service.File(ctx, nil, invalid)
	require.ErrorIs(t, err, application.ErrMediaUploadIntentUnavailable)
	require.False(t, found)

	_, found, err = service.File(ctx, auth, invalid)
	require.NoError(t, err)
	require.False(t, found)

	scope := mediaFileLookupScope(t, selectedID, locale.Ukrainian)
	_, err = owner.Exec(ctx, deleteMediaFixtureSQL, selectedID)
	require.NoError(t, err)

	_, found, err = service.File(ctx, auth, scope)
	require.NoError(t, err)
	require.False(t, found)

	_, found, err = service.File(ctx, auth, mediaFileLookupScope(t, firstID, locale.Ukrainian))
	require.NoError(t, err)
	require.True(t, found)
}

func mediaFileLookupScope(t *testing.T, value string, code locale.Code) application.MediaTextScope {
	t.Helper()

	mediaID, err := identifier.Parse(value)
	require.NoError(t, err)

	return application.MediaTextScope{MediaID: mediaID, Locale: code}
}
