//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAdminMediaReaderPreservesHistoricalRestoreSource(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	mediaID := seedMediaTextSubject(t, owner)
	first := appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 1, fixtureMediaAlt, nil)
	appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 2, "Зміна", nil)
	appendMediaText(t, owner, mediaID, schemaAuthorUkrainian, 3, fixtureMediaAlt, &first)

	ctx := t.Context()
	parsedID, err := identifier.Parse(mediaID)
	require.NoError(t, err)

	reader := postgres.NewAdminMediaReader(fixture.connection)
	scope := application.MediaTextScope{MediaID: parsedID, Locale: locale.Ukrainian}
	current, found, err := reader.FindAdminMediaText(ctx, scope)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 3, current.Head.Version)

	entries, err := reader.ListMediaHistory(ctx, scope, application.MetadataHead{
		RevisionID: identifier.ID{}, Version: 0,
	}, 3)
	require.NoError(t, err)
	require.Len(t, entries, 3)

	revision, found, err := reader.FindMediaRevision(ctx, scope, current.Head.RevisionID)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, application.MetadataRestore, revision.Summary.Action)
	require.NotNil(t, revision.RestoredFrom)
	require.Equal(t, entries[2].Head, *revision.RestoredFrom)
	require.Equal(t, current.Text, revision.Text)

	_, err = owner.Exec(ctx,
		"UPDATE public.media SET deleted_at=statement_timestamp(), updated_at=statement_timestamp() WHERE id=$1", mediaID)
	require.NoError(t, err)

	_, found, err = reader.FindAdminMediaText(ctx, scope)
	require.NoError(t, err)
	require.False(t, found)

	_, found, err = reader.FindMediaRevision(ctx, scope, current.Head.RevisionID)
	require.NoError(t, err)
	require.True(t, found)
}
