//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
)

func TestMediaDeleteStoreReplaysAndChecksAuthority(t *testing.T) {
	t.Parallel()

	fixture, mediumID := mediaTranslationDatabase(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewMediaDeleteService(postgres.NewMediaDeleteStore(pool))
	require.NoError(t, err)

	command := sharedFixtureCommandID(t)
	first, err := service.Delete(ctx, scope, command, mediumID)
	require.NoError(t, err)
	require.Equal(t, mediumID, first.MediaID)
	require.False(t, first.DeletedAt.IsZero())

	replayed, err := service.Delete(ctx, scope, command, mediumID)
	require.NoError(t, err)
	require.Equal(t, first, replayed)

	result, err := service.Delete(ctx, scope, command, sharedFixtureCommandID(t))
	require.ErrorIs(t, err, application.ErrCommandConflict)
	require.Zero(t, result)

	_, err = fixture.database.connection.Exec(ctx, "UPDATE public.cms_users SET active=false WHERE id=$1",
		acceptanceActorID)
	require.NoError(t, err)

	result, err = service.Delete(ctx, scope, command, mediumID)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Zero(t, result)
}

func TestMediaDeleteStoreWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	fixture, mediumID := mediaTranslationDatabase(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewMediaDeleteService(postgres.NewMediaDeleteStore(pool))
	require.NoError(t, err)
	_, err = fixture.database.connection.Exec(ctx, `CREATE FUNCTION public.reject_media_delete_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE='23514', MESSAGE='owned media delete commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_media_delete_fixture AFTER INSERT ON public.media_delete_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_media_delete_fixture()`)
	require.NoError(t, err)

	command := sharedFixtureCommandID(t)
	result, err := service.Delete(ctx, scope, command, mediumID)
	require.ErrorIs(t, err, application.ErrMediaDeleteUnavailable)
	require.Zero(t, result)

	_, err = fixture.database.connection.Exec(ctx,
		"DROP TRIGGER reject_media_delete_fixture ON public.media_delete_receipts")
	require.NoError(t, err)

	result, err = service.Delete(ctx, scope, command, mediumID)
	require.NoError(t, err)
	require.Equal(t, mediumID, result.MediaID)
}
