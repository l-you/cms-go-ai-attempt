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
)

type mediaHeadFixture struct {
	result application.MediaUploadObservation
	before func(context.Context)
	calls  int
	err    error
}

func (fixture *mediaHeadFixture) ReadMediaUploadHead(
	ctx context.Context, _ identifier.ID,
) (application.MediaUploadObservation, error) {
	fixture.calls++
	if fixture.before != nil {
		fixture.before(ctx)
	}

	return fixture.result, fixture.err
}

func TestUploadFinalizeStoreReplaysWithoutStorage(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	command := sharedFixtureCommandID(t)
	upload := seedMediaFinalizationIntent(ctx, t, fixture.database.connection, command.String(), false)

	var reader mediaHeadFixture

	reader.result.ByteLength = 42
	reader.result.ContentType = mediaPNG
	reader.result.ETag = `"0123456789abcdef"`
	reader.result.Version = "fixture-object-v1"

	service, err := application.NewMediaUploadFinalizeService(postgres.NewMediaUploadIntentStore(pool), &reader)
	require.NoError(t, err)

	reader.result.ByteLength = 43
	receipt, err := service.Finalize(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrMediaUploadObjectMismatch)
	require.Zero(t, receipt)
	assertUploadFinalizationUncommitted(ctx, t, fixture.database.connection, upload)

	reader.result.ByteLength = 42
	receipt, err = service.Finalize(ctx, scope, command)
	require.NoError(t, err)
	require.True(t, receipt.JobID.IsV7())
	require.Equal(t, upload, receipt.UploadID.String())
	assertMediaFinalizationLedger(ctx, t, fixture.database.connection, upload, receipt.JobID.String())

	reader.err = application.ErrMediaUploadFinalizeUnavailable
	replayed, err := service.Finalize(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, receipt, replayed)
	require.Equal(t, 2, reader.calls)
}

func TestUploadFinalizeStoreRechecksActorAfterHead(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	command := sharedFixtureCommandID(t)
	owner := fixture.database.connection
	upload := seedMediaFinalizationIntent(ctx, t, owner, command.String(), false)

	var reader mediaHeadFixture

	reader.result.ByteLength = 42
	reader.result.ContentType = mediaPNG
	reader.result.ETag = `"0123456789abcdef"`
	reader.before = func(headCtx context.Context) {
		bounded, cancelHead := context.WithTimeout(headCtx, time.Second)
		defer cancelHead()

		_, disableErr := owner.Exec(bounded, "UPDATE public.cms_users SET active = false WHERE id = $1", acceptanceActorID)
		require.NoError(t, disableErr)
	}

	service, err := application.NewMediaUploadFinalizeService(postgres.NewMediaUploadIntentStore(pool), &reader)
	require.NoError(t, err)

	receipt, err := service.Finalize(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Zero(t, receipt)
	require.Equal(t, 1, reader.calls)
	assertUploadFinalizationUncommitted(ctx, t, owner, upload)
}
