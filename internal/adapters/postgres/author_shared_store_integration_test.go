//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorSharedStoreRetiresAndRestoresAllLocales(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newAuthorSharedStoreFixture(ctx, t, role)
	created := fixture.createAuthor(ctx, t, "Shared author")
	otherLocale := addAuthorSharedFixtureLocale(ctx, t, fixture.pool, fixture.scope, created.AuthorID)
	target := content.AuthorSharedTarget{AuthorID: created.AuthorID, ExpectedRevisionID: created.GlobalRevisionID,
		ExpectedVersion: 1}
	edit := sharedFixtureEdit(t, target, "Changed shared author", identifier.ID{})
	edited, err := fixture.shared.Apply(ctx, fixture.scope, edit)
	require.NoError(t, err)
	assert.EqualValues(t, 2, edited.State.Head.Version)
	assertSharedProjectionLocales(ctx, t, fixture.role, edited, created.LocaleRevisionID, otherLocale)

	target.ExpectedRevisionID, target.ExpectedVersion = edited.State.Head.RevisionID, edited.State.Head.Version
	unchanged := sharedFixtureEdit(t, target, "Changed shared author", identifier.ID{})
	same, err := fixture.shared.Apply(ctx, fixture.scope, unchanged)
	require.NoError(t, err)
	assert.Equal(t, edited, same)

	restored := assertAuthorSharedRetirement(ctx, t, fixture, target, created, otherLocale)
	assertSharedEditRemovesDisabledLocale(ctx, t, fixture, restored, created.LocaleRevisionID)

	replayed, err := fixture.shared.Apply(ctx, fixture.scope, unchanged)
	require.NoError(t, err)
	assert.Equal(t, edited, replayed)
}

func TestAuthorSharedStoreRejectsConflictsWithoutWriting(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newAuthorSharedStoreFixture(ctx, t, role)
	created := fixture.createAuthor(ctx, t, "First author")
	other := fixture.createAuthor(ctx, t, "Second author")
	target := content.AuthorSharedTarget{
		AuthorID: created.AuthorID, ExpectedRevisionID: created.GlobalRevisionID, ExpectedVersion: 1,
	}
	duplicate := sharedFixtureEdit(t, target, "Second author", identifier.ID{})
	_, err := fixture.shared.Apply(ctx, fixture.scope, duplicate)
	require.ErrorIs(t, err, application.ErrAuthorSlugTaken)

	missing := sharedFixtureEdit(t, target, "Valid slug", created.AuthorID)
	_, err = fixture.shared.Apply(ctx, fixture.scope, missing)
	require.ErrorIs(t, err, application.ErrAuthorReferenceUnavailable)

	for _, revision := range []identifier.ID{other.GlobalRevisionID, created.LocaleRevisionID} {
		restore, err := content.NewAuthorSharedRestore(sharedFixtureCommandID(t), target, revision)
		require.NoError(t, err)
		_, err = fixture.shared.Apply(ctx, fixture.scope, restore)
		require.ErrorIs(t, err, application.ErrAuthorSharedSource)
	}

	target.ExpectedVersion++
	stale := sharedFixtureEdit(t, target, "Stale slug", identifier.ID{})
	_, err = fixture.shared.Apply(ctx, fixture.scope, stale)
	require.ErrorIs(t, err, application.ErrAuthorSharedStale)

	var writes int

	err = fixture.role.database.connection.QueryRow(ctx,
		"SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 6").Scan(&writes)
	require.NoError(t, err)
	assert.Zero(t, writes)
}

func assertAuthorSharedRetirement(
	ctx context.Context, t *testing.T, fixture authorSharedStoreFixture, target content.AuthorSharedTarget,
	created application.AuthorCreationReceipt, otherLocale identifier.ID,
) application.AuthorSharedReceipt {
	t.Helper()

	retire, err := content.NewAuthorSharedRetire(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	retired, err := fixture.shared.Apply(ctx, fixture.scope, retire)
	require.NoError(t, err)
	assert.True(t, retired.State.Retired)
	assertSharedProjectionLocales(ctx, t, fixture.role, retired, created.LocaleRevisionID, otherLocale)

	target.ExpectedRevisionID, target.ExpectedVersion = retired.State.Head.RevisionID, retired.State.Head.Version
	restore, err := content.NewAuthorSharedRestore(sharedFixtureCommandID(t), target, created.GlobalRevisionID)
	require.NoError(t, err)
	restored, err := fixture.shared.Apply(ctx, fixture.scope, restore)
	require.NoError(t, err)
	assert.False(t, restored.State.Retired)
	assert.EqualValues(t, 4, restored.State.Head.Version)
	assertSharedProjectionLocales(ctx, t, fixture.role, restored, created.LocaleRevisionID, otherLocale)

	replayed, err := fixture.shared.Apply(ctx, fixture.scope, retire)
	require.NoError(t, err)
	assert.Equal(t, retired, replayed)

	return restored
}

func assertSharedEditRemovesDisabledLocale(
	ctx context.Context, t *testing.T, fixture authorSharedStoreFixture,
	restored application.AuthorSharedReceipt, english identifier.ID,
) {
	t.Helper()

	_, err := fixture.role.database.connection.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)

	head := restored.State.Head
	target := content.AuthorSharedTarget{
		AuthorID: restored.AuthorID, ExpectedRevisionID: head.RevisionID, ExpectedVersion: head.Version,
	}
	edit := sharedFixtureEdit(t, target, "Only English projected", identifier.ID{})
	accepted, err := fixture.shared.Apply(ctx, fixture.scope, edit)
	require.NoError(t, err)

	assertSharedProjectionLocales(ctx, t, fixture.role, accepted, english, identifier.ID{})
}

type authorSharedStoreFixture struct {
	role   apiRoleFixture
	create *application.AuthorCreationService
	scope  *application.AuthScope
	pool   *pgxpool.Pool
	shared *application.AuthorSharedService
}

func newAuthorSharedStoreFixture(ctx context.Context, t *testing.T, role apiRoleFixture) authorSharedStoreFixture {
	t.Helper()

	create, scope := authorCreationStore(ctx, t, role)
	pool, err := postgres.Open(ctx, role.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	shared, err := application.NewAuthorSharedService(postgres.NewAuthorSharedStore(pool))
	require.NoError(t, err)

	return authorSharedStoreFixture{role: role, create: create, scope: scope, pool: pool, shared: shared}
}

func (fixture authorSharedStoreFixture) createAuthor(
	ctx context.Context, t *testing.T, slug string,
) application.AuthorCreationReceipt {
	t.Helper()

	request := authorCreationRequest(t, slug, identifier.ID{}, identifier.ID{})
	receipt, err := fixture.create.Create(ctx, fixture.scope, request)
	require.NoError(t, err)

	return receipt
}

func addAuthorSharedFixtureLocale(
	ctx context.Context, t *testing.T, pool *pgxpool.Pool, scope *application.AuthScope, authorID identifier.ID,
) identifier.ID {
	t.Helper()

	service, err := application.NewAuthorTranslationService(postgres.NewAuthorTranslationStore(pool))
	require.NoError(t, err)
	text, err := content.NewAuthorTranslation(locale.Ukrainian, "Автор", nil)
	require.NoError(t, err)
	command, err := content.NewAuthorTranslationAdd(sharedFixtureCommandID(t), authorID, text)
	require.NoError(t, err)
	receipt, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)

	return receipt.Head.RevisionID
}

func sharedFixtureEdit(
	t *testing.T, target content.AuthorSharedTarget, slug string, avatar identifier.ID,
) content.AuthorSharedCommand {
	t.Helper()

	user, err := identifier.Parse(acceptanceActorID)
	require.NoError(t, err)
	profile, err := content.NewAuthorProfile(slug, user, avatar)
	require.NoError(t, err)
	command, err := content.NewAuthorSharedEdit(sharedFixtureCommandID(t), target, profile)
	require.NoError(t, err)

	return command
}

func sharedFixtureCommandID(t *testing.T) identifier.ID {
	t.Helper()

	id, err := identifier.NewV7(time.Now())
	require.NoError(t, err)

	return id
}

func assertSharedProjectionLocales(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
	receipt application.AuthorSharedReceipt, english, ukrainian identifier.ID,
) {
	t.Helper()

	var total, exact int

	err := fixture.database.connection.QueryRow(ctx, `SELECT count(*), count(*) FILTER (
        WHERE author_global_revision_id = $2 AND
            ((locale = 'en-US' AND author_locale_revision_id = $3)
                OR (locale = 'uk-UA' AND author_locale_revision_id = $4)))
        FROM public.search_documents WHERE subject_kind = 2 AND subject_id = $1`,
		receipt.AuthorID.String(), receipt.State.Head.RevisionID.String(), english.String(), ukrainian.String()).
		Scan(&total, &exact)
	require.NoError(t, err)

	expected := 2

	if !ukrainian.Valid() {
		expected = 1
	}

	if receipt.State.Retired {
		expected = 0
	}

	assert.Equal(t, expected, total)
	assert.Equal(t, expected, exact)
}
