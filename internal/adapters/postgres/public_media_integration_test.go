//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPublicMediaReaderUsesOnlyGrantedProjectionColumns(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	mediaID := seedMediaTextSubject(t, owner)
	appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)

	ctx := t.Context()
	require.NoError(t, postgres.NewAPIReadiness(fixture.connection).Ready(ctx))

	parsedID, err := identifier.Parse(mediaID)
	require.NoError(t, err)

	reader := postgres.NewPublicMediaReader(fixture.connection)
	result, found, err := reader.FindPublicMedia(ctx, parsedID, locale.Ukrainian)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, parsedID, result.ID)
	require.Equal(t, fixtureMediaAlt, result.Text.Alt())

	for _, forbidden := range []string{
		"SELECT created_by FROM public.media",
		"SELECT object_key FROM public.media_blobs",
		"SELECT origin FROM public.media_translations",
		"SELECT subject_kind FROM public.media_translation_revisions",
		"UPDATE public.media_translations SET alt_text='forbidden'",
	} {
		_, err = fixture.connection.Exec(ctx, forbidden)
		requireJobSQLState(t, err, "42501")
	}
}
