//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagWriteStoreCommitsScopedEditsAndReplay(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newTagWriteStoreFixture(ctx, t, role)
	created, err := fixture.create.Create(ctx, fixture.scope,
		tagCreationRequest(t, sharedFixtureCommandID(t), "First", "Initial"))
	require.NoError(t, err)

	target := content.TagWriteTarget{TagID: created.TagID, Locale: "", ExpectedRevisionID: created.GlobalRevisionID,
		ExpectedVersion: 1}
	name, err := content.NewTagIdentifier("Changed")
	require.NoError(t, err)
	command, err := content.NewTagIdentifierEdit(sharedFixtureCommandID(t), target, name)
	require.NoError(t, err)
	edited, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.EqualValues(t, 2, edited.State.Head.Version)
	require.False(t, edited.State.Retired)

	replayed, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.NoError(t, err)
	require.Equal(t, edited, replayed)

	translation, err := content.NewTagTranslation(locale.Ukrainian, "Назва")
	require.NoError(t, err)
	add, err := content.NewTagLocaleAdd(sharedFixtureCommandID(t), created.TagID, translation)
	require.NoError(t, err)
	added, err := fixture.writes.Apply(ctx, fixture.scope, add)
	require.NoError(t, err)
	require.EqualValues(t, 1, added.State.Head.Version)

	var count int

	require.NoError(t, fixture.role.database.connection.QueryRow(ctx, `SELECT count(*) FROM public.search_documents
        WHERE subject_kind = 3 AND subject_id = $1 AND tag_global_revision_id = $2`,
		created.TagID.String(), edited.State.Head.RevisionID.String()).Scan(&count))
	require.Equal(t, 2, count)

	_, err = fixture.role.database.connection.Exec(ctx, "UPDATE public.cms_users SET active = false")
	require.NoError(t, err)
	denied, err := fixture.writes.Apply(ctx, fixture.scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Zero(t, denied)
}
