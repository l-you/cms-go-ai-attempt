//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestAuthorCreationStoreProtectsAvatarFromSoftDeletion(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := authorCreationStore(ctx, t, fixture)
	avatar := createAuthorStoreAvatar(t, fixture.database.connection)
	command := authorCreationRequest(t, "Author with avatar", identifier.ID{}, avatar)
	receipt, err := service.Create(ctx, scope, command)
	require.NoError(t, err)
	assertAuthorCreationBundle(t, fixture, receipt)

	_, err = fixture.database.connection.Exec(t.Context(), `UPDATE public.media
        SET deleted_at = statement_timestamp(), updated_at = statement_timestamp() WHERE id = $1`, avatar.String())
	requireJobSQLState(t, err, "23001")
}

func TestAuthorCreationStoreRejectsSoftDeletedAvatar(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := authorCreationStore(ctx, t, fixture)
	avatar := createAuthorStoreAvatar(t, fixture.database.connection)
	_, err := fixture.database.connection.Exec(t.Context(), `UPDATE public.media
        SET deleted_at = statement_timestamp(), updated_at = statement_timestamp() WHERE id = $1`, avatar.String())
	require.NoError(t, err)
	command := authorCreationRequest(t, "Author with deleted avatar", identifier.ID{}, avatar)
	receipt, err := service.Create(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrAuthorReferenceUnavailable)
	require.Zero(t, receipt)
}

func createAuthorStoreAvatar(t *testing.T, connection *pgx.Conn) identifier.ID {
	t.Helper()

	var blobID, avatarID string

	err := connection.QueryRow(t.Context(), mediaBlobInsert+" RETURNING id::text",
		mediaFixtureDigest(t), 512, mediaPNG, 32, 64).Scan(&blobID)
	require.NoError(t, err)
	err = connection.QueryRow(t.Context(), mediaRecordInsert+" RETURNING id::text",
		blobID, "author-store.png", acceptanceActorID).Scan(&avatarID)
	require.NoError(t, err)
	avatar, err := identifier.Parse(avatarID)
	require.NoError(t, err)

	return avatar
}

func TestAuthorCreationStoreUpgradesPopulatedAvatarHistory(t *testing.T) {
	t.Parallel()

	const (
		baseline = "20261106000600"
		upgraded = "20261106000700"
	)

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeAuthorAvatar)

	requireAuthorFixtureSchema(t, database.connection, baseline)
	_, err := database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)
	avatar := createAuthorStoreAvatar(t, database.connection)
	params := authorCreateSQLParams(t)
	require.NoError(t, params.AvatarID.Scan(avatar.String()))
	_, err = sqlgen.New(database.connection).CreateAuthorWithInitialTranslation(t.Context(), params)
	require.NoError(t, err)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, upgraded)

	var available bool

	err = database.connection.QueryRow(t.Context(), `SELECT media.available
        FROM public.author_revisions AS revision JOIN public.media ON media.id = revision.avatar_id
        WHERE revision.id = $1`, params.GlobalRevisionID).Scan(&available)
	require.NoError(t, err)
	require.True(t, available)
}

func requireAuthorFixtureSchema(t *testing.T, connection *pgx.Conn, expected string) {
	t.Helper()

	var version string

	err := connection.QueryRow(t.Context(),
		"SELECT max(version) FROM atlas_schema_revisions.atlas_schema_revisions").Scan(&version)
	require.NoError(t, err)
	require.Equal(t, expected, version)
}
