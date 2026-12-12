//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestMediaDownloadReaderResolvesLiveVerifiedBlob(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	raw := seedMediaTextSubject(t, owner)
	mediaID, err := identifier.Parse(raw)
	require.NoError(t, err)

	reader := postgres.NewMediaDownloadReader(fixture.connection)
	blob, found, err := reader.FindMediaDownloadBlob(t.Context(), mediaID)
	require.NoError(t, err)
	require.True(t, found)
	require.EqualValues(t, 42, blob.ByteLength())

	var storedKey string

	err = owner.QueryRow(t.Context(), `SELECT blob.object_key FROM media_blobs blob
 JOIN media ON media.blob_id=blob.id WHERE media.id=$1`, raw).Scan(&storedKey)
	require.NoError(t, err)
	require.Equal(t, storedKey, blob.Key())
	_, err = owner.Exec(t.Context(), deleteMediaFixtureSQL, raw)
	require.NoError(t, err)
	_, found, err = reader.FindMediaDownloadBlob(t.Context(), mediaID)
	require.NoError(t, err)
	require.False(t, found)

	var absent identifier.ID

	_, found, err = reader.FindMediaDownloadBlob(t.Context(), absent)
	require.NoError(t, err)
	require.False(t, found)
}

func TestMediaDownloadReaderRetainsRestrictedAuthority(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	seedMediaTextSubject(t, fixture.database.connection)
	require.NoError(t, postgres.NewAPIReadiness(fixture.connection).Ready(t.Context()))

	for _, query := range []string{
		"SELECT object_key FROM public.media_blobs",
		"SELECT created_by FROM public.media",
		"UPDATE public.media_blobs SET sha256_digest=decode(repeat('00',32),'hex')",
		"DELETE FROM public.media_blobs",
	} {
		_, err := fixture.connection.Exec(t.Context(), query)
		requireJobSQLState(t, err, "42501")
	}
}
