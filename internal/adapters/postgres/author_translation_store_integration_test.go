//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorTranslationStoreEditsAndRestoresThroughRestrictedEditor(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	create, scope := authorCreationStore(ctx, t, fixture)
	created, err := create.Create(ctx, scope, authorCreationRequest(t, "Writer", identifier.ID{}, identifier.ID{}))
	require.NoError(t, err)
	other, err := create.Create(ctx, scope, authorCreationRequest(t, "Another writer", identifier.ID{}, identifier.ID{}))
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewAuthorTranslationService(postgres.NewAuthorTranslationStore(pool))
	require.NoError(t, err)

	target := content.AuthorTranslationTarget{
		AuthorID: created.AuthorID, Locale: locale.English, ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1,
	}
	edit := fixtureAuthorTranslationEdit(t, target, "Edited profile")
	edited, err := service.Apply(ctx, scope, edit)
	require.NoError(t, err)
	assert.EqualValues(t, 2, edited.Head.Version)

	stale := fixtureAuthorTranslationEdit(t, target, "Stale profile")
	_, err = service.Apply(ctx, scope, stale)
	require.ErrorIs(t, err, application.ErrAuthorTranslationStale)

	target.ExpectedRevisionID, target.ExpectedVersion = edited.Head.RevisionID, edited.Head.Version
	assertTranslationRejectsForeignSource(ctx, t, fixture, service, scope, target, other.LocaleRevisionID)

	restore := fixtureAuthorTranslationRestore(t, target, created.LocaleRevisionID)
	restored, err := service.Apply(ctx, scope, restore)
	require.NoError(t, err)
	assert.EqualValues(t, 3, restored.Head.Version)

	replay, err := service.Apply(ctx, scope, edit)
	require.NoError(t, err)
	assert.Equal(t, edited, replay)
	assertRestrictedTranslationBundle(t, fixture, restored)
}

func fixtureAuthorTranslationEdit(
	t *testing.T, target content.AuthorTranslationTarget, name string,
) content.AuthorTranslationCommand {
	t.Helper()

	commandID, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	text, err := content.NewAuthorTranslation(target.Locale, name, nil)
	require.NoError(t, err)
	command, err := content.NewAuthorTranslationEdit(commandID, target, text)
	require.NoError(t, err)

	return command
}

func fixtureAuthorTranslationRestore(
	t *testing.T, target content.AuthorTranslationTarget, source identifier.ID,
) content.AuthorTranslationCommand {
	t.Helper()

	commandID, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	command, err := content.NewAuthorTranslationRestore(commandID, target, source)
	require.NoError(t, err)

	return command
}

func assertRestrictedTranslationBundle(
	t *testing.T, fixture apiRoleFixture, restored application.AuthorTranslationReceipt,
) {
	t.Helper()

	var title string

	var audits, receipts, snapshots int

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT
        (SELECT display_title FROM public.search_documents WHERE subject_id = $1 AND author_locale_revision_id = $2),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 5 AND target_author_id = $1),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 5 AND result_author_id = $1),
        (SELECT count(*) FROM public.author_translation_revisions WHERE author_id = $1 AND locale = 'en-US')`,
		restored.AuthorID.String(), restored.Head.RevisionID.String()).Scan(&title, &audits, &receipts, &snapshots)
	require.NoError(t, err)
	assert.Equal(t, "Author name", title)
	assert.Equal(t, []int{2, 2, 3}, []int{audits, receipts, snapshots})
}

func assertTranslationRejectsForeignSource(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.AuthorTranslationService,
	scope *application.AuthScope, target content.AuthorTranslationTarget, otherAuthorSource identifier.ID,
) {
	t.Helper()

	var localizedID string

	err := fixture.database.connection.QueryRow(ctx, `WITH head AS (
        INSERT INTO public.author_translations (author_id, locale, name, origin, row_version, current_revision_id)
        VALUES ($1, 'uk-UA', 'Автор', 1, 1, uuidv7())
        RETURNING author_id, locale, name, row_version, current_revision_id
    )
    INSERT INTO public.author_translation_revisions (id, author_id, locale, row_version, change_id, name)
    SELECT head.current_revision_id, head.author_id, head.locale, head.row_version, source.change_id, head.name
    FROM head JOIN public.author_translation_revisions AS source ON source.author_id = head.author_id
        AND source.locale = 'en-US' AND source.row_version = 1
    RETURNING id::text`, target.AuthorID.String()).Scan(&localizedID)
	require.NoError(t, err)
	otherLocaleSource, err := identifier.Parse(localizedID)
	require.NoError(t, err)

	for _, source := range []identifier.ID{otherAuthorSource, otherLocaleSource} {
		wrongScope := fixtureAuthorTranslationRestore(t, target, source)
		_, err = service.Apply(ctx, scope, wrongScope)
		require.ErrorIs(t, err, application.ErrAuthorTranslationSource)
	}
}
