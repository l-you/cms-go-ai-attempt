//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestUploadIntentRestrictedStoreReplayAndAuthority(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := mediaIntentFixture(ctx, t, fixture)
	command := sharedFixtureCommandID(t)
	input, err := media.NewUploadMetadata("Фото.webp", "image/webp", 42, nil)
	require.NoError(t, err)

	first, err := service.Create(ctx, scope, command, input)
	require.NoError(t, err)
	require.True(t, first.ID.IsV7())
	require.Equal(t, media.UploadLifetime, first.ExpiresAt.Sub(first.CreatedAt))

	replayed, err := service.Create(ctx, scope, command, input)
	require.NoError(t, err)
	require.Equal(t, first, replayed)

	changed, err := media.NewUploadMetadata("Фото.webp", "image/webp", 43, nil)
	require.NoError(t, err)

	result, err := service.Create(ctx, scope, command, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	require.Zero(t, result)

	_, err = fixture.connection.Exec(ctx, "UPDATE public.media_uploads SET upload_state = 1 WHERE id = $1",
		first.ID.String())
	requireJobSQLState(t, err, "42501")

	_, err = fixture.database.connection.Exec(ctx, "UPDATE public.cms_users SET active = false WHERE id = $1",
		acceptanceActorID)
	require.NoError(t, err)

	result, err = service.Create(ctx, scope, command, input)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Zero(t, result)
}

func TestUploadIntentRestrictedStoreWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := mediaIntentFixture(ctx, t, fixture)
	owner := fixture.database.connection
	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_upload_intent_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned media intent commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_upload_intent_fixture AFTER INSERT ON public.media_uploads
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_upload_intent_fixture()`)
	require.NoError(t, err)

	input, err := media.NewUploadMetadata("output.webp", "image/webp", 42, nil)
	require.NoError(t, err)

	command := sharedFixtureCommandID(t)
	result, err := service.Create(ctx, scope, command, input)
	require.ErrorIs(t, err, application.ErrMediaUploadIntentUnavailable)
	require.Zero(t, result)

	_, err = owner.Exec(ctx, "DROP TRIGGER reject_upload_intent_fixture ON public.media_uploads")
	require.NoError(t, err)

	result, err = service.Create(ctx, scope, command, input)
	require.NoError(t, err)
	require.True(t, result.ID.IsV7())
}

func mediaIntentFixture(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.MediaUploadIntentService, *application.AuthScope) {
	t.Helper()

	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewMediaUploadIntentService(postgres.NewMediaUploadIntentStore(pool))
	require.NoError(t, err)

	return service, scope
}
