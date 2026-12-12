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
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestMediaTranslationStoreAppliesAndReplays(t *testing.T) {
	t.Parallel()

	fixture, mediaID := mediaTranslationDatabase(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	service, scope := mediaTranslationServiceFixture(ctx, t, fixture)
	command, err := media.NewAddTranslation(sharedFixtureCommandID(t), mediaID, locale.Ukrainian,
		mediaTranslationText(t, fixtureMediaAlt))
	require.NoError(t, err)

	first, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.EqualValues(t, 1, first.Head.Version)

	normalEdit := mediaTranslationEdit(t, mediaID, first.Head, "Виправлений підпис")
	next, err := service.Apply(ctx, scope, normalEdit)
	require.NoError(t, err)
	require.EqualValues(t, 2, next.Head.Version)

	replayed, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, first, replayed)

	changed, err := media.NewAddTranslation(command.ID(), mediaID, locale.Ukrainian, mediaTranslationText(t, "Інший"))
	require.NoError(t, err)

	result, err := service.Apply(ctx, scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	require.Zero(t, result)

	result, err = service.Apply(ctx, scope, mediaTranslationEdit(t, mediaID, first.Head, "Застарілий запис"))
	require.ErrorIs(t, err, application.ErrMediaTranslationStale)
	require.Zero(t, result)

	wrongHead := next.Head
	wrongHead.RevisionID = first.Head.RevisionID

	result, err = service.Apply(ctx, scope, mediaTranslationEdit(t, mediaID, wrongHead, "Невірна ревізія"))
	require.ErrorIs(t, err, application.ErrMediaTranslationStale)
	require.Zero(t, result)

	restore, err := media.NewRestoreTranslation(sharedFixtureCommandID(t), mediaID, locale.Ukrainian, 2,
		next.Head.RevisionID, first.Head.RevisionID)
	require.NoError(t, err)

	result, err = service.Apply(ctx, scope, restore)
	require.NoError(t, err)
	require.EqualValues(t, 3, result.Head.Version)

	_, err = fixture.database.connection.Exec(ctx, "UPDATE public.cms_users SET active = false WHERE id = $1",
		acceptanceActorID)
	require.NoError(t, err)

	result, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Zero(t, result)
}

func TestMediaTranslationStoreWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	fixture, mediaID := mediaTranslationDatabase(t)

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	service, scope := mediaTranslationServiceFixture(ctx, t, fixture)
	owner := fixture.database.connection
	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_media_translation_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned media translation commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_media_translation_fixture
		AFTER INSERT ON public.media_translation_command_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_media_translation_fixture()`)
	require.NoError(t, err)

	command, err := media.NewAddTranslation(sharedFixtureCommandID(t), mediaID, locale.Ukrainian,
		mediaTranslationText(t, fixtureMediaAlt))
	require.NoError(t, err)

	result, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrMediaTranslationUnavailable)
	require.Zero(t, result)

	_, err = owner.Exec(ctx, "DROP TRIGGER reject_media_translation_fixture ON public.media_translation_command_receipts")
	require.NoError(t, err)

	result, err = service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.EqualValues(t, 1, result.Head.Version)
}

func mediaTranslationDatabase(t *testing.T) (apiRoleFixture, identifier.ID) {
	t.Helper()

	fixture := newAPIRoleFixture(t)
	raw := seedMediaTextSubject(t, fixture.database.connection)
	mediaID, err := identifier.Parse(raw)
	require.NoError(t, err)

	return fixture, mediaID
}

func mediaTranslationServiceFixture(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.MediaTranslationService, *application.AuthScope) {
	t.Helper()

	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewMediaTranslationService(postgres.NewMediaTranslationStore(pool))
	require.NoError(t, err)

	return service, scope
}

func mediaTranslationEdit(
	t *testing.T, mediaID identifier.ID, head application.MetadataHead, alt string,
) media.TranslationCommand {
	t.Helper()

	commandID := sharedFixtureCommandID(t)
	command, err := media.NewEditTranslation(commandID, mediaID, locale.Ukrainian, head.Version, head.RevisionID,
		mediaTranslationText(t, alt))
	require.NoError(t, err)

	return command
}

func mediaTranslationText(t *testing.T, alt string) media.LocalizedText {
	t.Helper()

	text, err := media.NewLocalizedText(alt, nil, nil)
	require.NoError(t, err)

	return text
}
