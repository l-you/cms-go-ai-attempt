//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type tagWriteStoreFixture struct {
	role   apiRoleFixture
	scope  application.Authorization
	writes *application.TagWriteService
	create *application.TagCreationService
}

func newTagWriteStoreFixture(ctx context.Context, t *testing.T, role apiRoleFixture) tagWriteStoreFixture {
	t.Helper()

	_, scope := authorCreationStore(ctx, t, role)
	pool, err := postgres.Open(ctx, role.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	create, err := application.NewTagCreationService(postgres.NewTagCreationStore(pool))
	require.NoError(t, err)
	writes, err := application.NewTagWriteService(postgres.NewTagWriteStore(pool))
	require.NoError(t, err)

	return tagWriteStoreFixture{role: role, scope: scope, writes: writes, create: create}
}

func TestTagWriteStoreLocaleNoopRestoreAndRetirement(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	created, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Lifecycle", "Initial"))
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: locale.English,
		ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1}
	command := tagTitleEditFixture(t, target, "Edited")
	edited, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.EqualValues(t, 2, edited.State.Head.Version)

	target.ExpectedRevisionID, target.ExpectedVersion = edited.State.Head.RevisionID, edited.State.Head.Version
	unchanged, err := fixture.writes.Apply(ctx, fixture.scope, tagTitleEditFixture(t, target, "Edited"))
	require.NoError(t, err)
	require.Equal(t, edited, unchanged)
	restore, err := content.NewTagRestore(sharedFixtureCommandID(t), target, created.LocaleRevisionID)
	require.NoError(t, err)
	restored, err := fixture.writes.Apply(ctx, fixture.scope, restore)
	require.NoError(t, err)
	require.EqualValues(t, 3, restored.State.Head.Version)
	target.ExpectedRevisionID, target.ExpectedVersion = restored.State.Head.RevisionID, restored.State.Head.Version

	retired := retireTagStoreFixture(ctx, t, fixture, created)
	_, err = fixture.writes.Apply(ctx, fixture.scope, tagTitleEditFixture(t, target, "Refused"))
	require.ErrorIs(t, err, application.ErrTagRetired)

	shared := content.TagWriteTarget{TagID: created.TagID, Locale: "", ExpectedRevisionID: retired.State.Head.RevisionID,
		ExpectedVersion: retired.State.Head.Version}
	restore, err = content.NewTagRestore(sharedFixtureCommandID(t), shared, created.GlobalRevisionID)
	require.NoError(t, err)
	reactivated, err := fixture.writes.Apply(ctx, fixture.scope, restore)
	require.NoError(t, err)
	require.False(t, reactivated.State.Retired)

	replayed, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.Equal(t, edited, replayed)

	var title string

	require.NoError(t, fixture.role.database.connection.QueryRow(ctx, `SELECT display_title FROM public.search_documents
        WHERE subject_kind = 3 AND subject_id = $1 AND locale = 'en-US'`, created.TagID.String()).Scan(&title))
	require.Equal(t, "Initial", title)
}

func tagTitleEditFixture(t *testing.T, target content.TagWriteTarget, title string) content.TagWriteCommand {
	t.Helper()

	text, err := content.NewTagTranslation(target.Locale, title)
	require.NoError(t, err)
	command, err := content.NewTagTitleEdit(sharedFixtureCommandID(t), target, text)
	require.NoError(t, err)

	return command
}

func retireTagStoreFixture(
	ctx context.Context, t *testing.T, fixture tagWriteStoreFixture, created application.TagCreationReceipt,
) application.TagWriteReceipt {
	t.Helper()

	target := content.TagWriteTarget{TagID: created.TagID, Locale: "", ExpectedRevisionID: created.GlobalRevisionID,
		ExpectedVersion: 1}
	command, err := content.NewTagRetire(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	retired, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.True(t, retired.State.Retired)

	var count int

	require.NoError(t, fixture.role.database.connection.QueryRow(ctx,
		"SELECT count(*) FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1",
		created.TagID.String()).Scan(&count))
	require.Zero(t, count)

	return retired
}

func TestTagWriteStoreRejectsStaleAndWrongSources(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	created, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Conflicts", "Initial"))
	require.NoError(t, err)
	other, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "Other", "Foreign"))
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: locale.English,
		ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1}

	for _, source := range []identifier.ID{other.LocaleRevisionID, created.GlobalRevisionID} {
		command, buildError := content.NewTagRestore(sharedFixtureCommandID(t), target, source)
		require.NoError(t, buildError)

		_, err = fixture.writes.Apply(ctx, fixture.scope, command)
		require.ErrorIs(t, err, application.ErrTagRestoreSource)
	}

	command := tagTitleEditFixture(t, target, "Changed")
	edited, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	_, err = fixture.writes.Apply(ctx, fixture.scope, tagTitleEditFixture(t, target, "Stale"))
	require.ErrorIs(t, err, application.ErrTagWriteStale)
	text, err := content.NewTagTranslation(locale.English, "Changed payload")
	require.NoError(t, err)
	changed, err := content.NewTagTitleEdit(command.CommandID(), target, text)
	require.NoError(t, err)
	_, err = fixture.writes.Apply(ctx, fixture.scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	replayed, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.Equal(t, edited, replayed)
}
