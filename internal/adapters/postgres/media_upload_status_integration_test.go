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
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestMediaUploadStatusReadsOwnIntent(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	intents, authorization := mediaIntentFixture(ctx, t, fixture)
	metadata, err := media.NewUploadMetadata("pending.png", "image/png", 42, nil)
	require.NoError(t, err)
	intent, err := intents.Create(ctx, authorization, sharedFixtureCommandID(t), metadata)
	require.NoError(t, err)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	status := application.NewMediaUploadStatusService(postgres.NewMediaUploadStatusReader(pool))
	progress, found, err := status.Read(ctx, authorization, intent.ID)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, application.MediaWaitingForUpload, progress.State)
	require.Equal(t, intent.ID, progress.UploadID)
	require.Equal(t, intent.ExpiresAt, progress.ExpiresAt)
	require.Zero(t, progress.JobID)
	require.Zero(t, progress.MediaID)

	_, found, err = status.Read(ctx, authorization, sharedFixtureCommandID(t))
	require.NoError(t, err)
	require.False(t, found)
}

func TestMediaUploadStatusTracksVerificationAndCompletion(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	claim := seedMediaCompletionClaim(t, fixture.database.connection, mediaTestLeaseMillis)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, authorization := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	status := application.NewMediaUploadStatusService(postgres.NewMediaUploadStatusReader(pool))
	upload := parseMediaStatusID(t, claim.upload)
	progress, found, err := status.Read(ctx, authorization, upload)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, application.MediaVerifying, progress.State)

	completed := completeMediaFixture(t, fixture.database.connection, claim, mediaFixtureDigest(t))
	require.NotNil(t, completed)

	progress, found, err = status.Read(ctx, authorization, upload)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, application.MediaReady, progress.State)
	require.Equal(t, *completed, progress.MediaID.String())

	reader := postgres.NewMediaUploadStatusReader(pool)
	_, found, err = reader.FindMediaUploadProgress(ctx, sharedFixtureCommandID(t), upload)
	require.NoError(t, err)
	require.False(t, found)
}

func TestMediaUploadStatusReportsFailureAndExpiredIntent(t *testing.T) {
	t.Parallel()

	fixture := authorCreationStoreFixture(t)
	owner := fixture.database.connection
	claim := seedMediaCompletionClaim(t, owner, mediaTestLeaseMillis)
	expired := seedMediaFinalizationIntent(t.Context(), t, owner, sharedFixtureCommandID(t).String(), true)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	_, authorization := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	status := application.NewMediaUploadStatusService(postgres.NewMediaUploadStatusReader(pool))
	_, err = owner.Exec(ctx, "SELECT public.fail_media_verification($1,$2,1)", claim.job, claim.owner)
	require.NoError(t, err)

	progress, found, err := status.Read(ctx, authorization, parseMediaStatusID(t, claim.upload))
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, application.MediaFailed, progress.State)
	progress, found, err = status.Read(ctx, authorization, parseMediaStatusID(t, expired))
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, application.MediaExpired, progress.State)
}

func parseMediaStatusID(t *testing.T, value string) identifier.ID {
	t.Helper()

	id, err := identifier.Parse(value)
	require.NoError(t, err)

	return id
}
