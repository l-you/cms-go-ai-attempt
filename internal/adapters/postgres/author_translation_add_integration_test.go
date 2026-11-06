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

func TestAuthorTranslationAddStoresInitialReceiptAndSearch(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	create, scope := authorCreationStore(ctx, t, fixture)
	initial := authorCreationRequest(t, "Writer with locale", identifier.ID{}, identifier.ID{})
	created, err := create.Create(ctx, scope, initial)
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewAuthorTranslationService(postgres.NewAuthorTranslationStore(pool))
	require.NoError(t, err)
	text, err := content.NewAuthorTranslation(locale.Ukrainian, "Новий автор", nil)
	require.NoError(t, err)
	add, err := content.NewAuthorTranslationAdd(initial.CommandID(), created.AuthorID, text)
	require.NoError(t, err)

	accepted, err := service.Apply(ctx, scope, add)
	require.NoError(t, err)
	assert.EqualValues(t, 1, accepted.Head.Version)
	assert.Equal(t, locale.Ukrainian, accepted.Locale)
	assertAddedAuthorTranslation(t, fixture, accepted, created.GlobalRevisionID)

	commandID, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	duplicate, err := content.NewAuthorTranslationAdd(commandID, created.AuthorID, text)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, duplicate)
	require.ErrorIs(t, err, application.ErrAuthorTranslationStale)

	target := content.AuthorTranslationTarget{
		AuthorID: created.AuthorID, Locale: locale.Ukrainian,
		ExpectedRevisionID: accepted.Head.RevisionID, ExpectedVersion: 1,
	}
	edit := fixtureAuthorTranslationEdit(t, target, "Змінений автор")
	edited, err := service.Apply(ctx, scope, edit)
	require.NoError(t, err)
	assert.EqualValues(t, 2, edited.Head.Version)

	replayed, err := service.Apply(ctx, scope, add)
	require.NoError(t, err)
	assert.Equal(t, accepted, replayed)

	missing, err := content.NewAuthorTranslationAdd(commandID, created.GlobalRevisionID, text)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, missing)
	require.ErrorIs(t, err, application.ErrAuthorTranslationNotFound)
}

func assertAddedAuthorTranslation(
	t *testing.T, fixture apiRoleFixture, receipt application.AuthorTranslationReceipt, globalID identifier.ID,
) {
	t.Helper()

	var title string

	var audits int

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT
        (SELECT display_title FROM public.search_documents WHERE subject_id = $1
            AND locale = 'uk-UA' AND author_locale_revision_id = $2 AND author_global_revision_id = $3),
        (SELECT count(*) FROM public.audit_events
            WHERE operation_code = 5 AND action_code = 7 AND target_author_id = $1)`,
		receipt.AuthorID.String(), receipt.Head.RevisionID.String(), globalID.String()).Scan(&title, &audits)
	require.NoError(t, err)
	assert.Equal(t, "Новий автор", title)
	assert.Equal(t, 1, audits)
}
