package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/media"
)

type mediaSigningIntentFixture struct {
	actor     identity.User
	receipt   application.MediaUploadIntent
	commitErr error
	committed bool
}

func (fixture *mediaSigningIntentFixture) TransactMediaUploadIntent(
	_ context.Context, work func(application.MediaUploadIntentTransaction) error,
) error {
	err := work(fixture)
	if err != nil {
		return err
	}

	fixture.committed = fixture.commitErr == nil

	return fixture.commitErr
}

func (fixture *mediaSigningIntentFixture) LockActor(
	_ context.Context, _ identifier.ID,
) (identity.User, bool, error) {
	return fixture.actor, true, nil
}

func (fixture *mediaSigningIntentFixture) InsertMediaUploadIntent(
	_ context.Context, _, _ identifier.ID, _ media.UploadMetadata, _ [32]byte,
) (application.MediaUploadIntent, bool, error) {
	return fixture.receipt, true, nil
}

func (fixture *mediaSigningIntentFixture) ReadMediaUploadIntent(
	_ context.Context, _, _ identifier.ID,
) (application.MediaUploadIntent, [32]byte, error) {
	return fixture.receipt, [32]byte{}, errPrivateLinkCreation
}

type mediaSignerObserver struct {
	fixture *mediaSigningIntentFixture
	calls   int
}

func (observer *mediaSignerObserver) SignMediaUploadPUT(
	_ context.Context, intent application.MediaUploadIntent, metadata media.UploadMetadata, _ time.Time,
) (application.MediaUploadPUT, error) {
	observer.calls++
	if !observer.fixture.committed || observer.fixture.receipt != intent {
		return application.MediaUploadPUT{}, errPrivateLinkCreation
	}

	return application.NewMediaUploadPUT("https://fixture.example.test/upload", metadata.MIME(), "", intent.ExpiresAt), nil
}

func TestMediaUploadIssuesGrantOnlyAfterCommit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	scope := fixtureScope(ctx, t, auth)
	metadata, err := media.NewUploadMetadata("asset.png", "image/png", 1, nil)
	require.NoError(t, err)

	var fixture mediaSigningIntentFixture

	fixture.actor = auth.user
	fixture.receipt.ID = auth.user.ID()
	fixture.commitErr = errPrivateLinkCreation
	observer := &mediaSignerObserver{fixture: &fixture, calls: 0}
	intents, err := application.NewMediaUploadIntentService(&fixture)
	require.NoError(t, err)
	service, err := application.NewMediaUploadService(intents, observer)
	require.NoError(t, err)

	grant, err := service.Create(ctx, scope, auth.user.ID(), metadata)
	require.ErrorIs(t, err, application.ErrMediaUploadIntentUnavailable)
	require.Zero(t, grant)
	require.Zero(t, observer.calls)

	fixture.commitErr = nil
	grant, err = service.Create(ctx, scope, auth.user.ID(), metadata)
	require.NoError(t, err)
	require.Equal(t, fixture.receipt.ID, grant.UploadID)
	require.NotEmpty(t, grant.PUT.URL())
	require.Equal(t, 1, observer.calls)
}
