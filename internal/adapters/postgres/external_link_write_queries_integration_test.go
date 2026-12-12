//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkWriteQueriesKeepLocaleScopesIndependent(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newExternalLinkLocalesFixture(t)
	owner := fixture.database.connection
	queries := sqlgen.New(owner)
	params := sqlgen.SaveExternalLinkTitleParams{
		LinkID: fixture.shared.linkID, Locale: string(locale.English), Title: externalLinkSQLTitle,
		ExpectedRevisionID: fixture.english.revisionID, ExpectedVersion: 1,
		ActorID:   externalLinkCreateSQLParams(t, externalLinkLocaleTarget).ActorID,
		CommandID: newAuthorSQLID(t), ChangeID: newAuthorSQLID(t), RevisionID: newAuthorSQLID(t),
	}
	saved, err := queries.SaveExternalLinkTitle(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, params.RevisionID, saved.ID)
	assert.Equal(t, externalLinkSQLTitle, saved.Title)
	assert.EqualValues(t, 2, saved.RowVersion)

	_, err = queries.SaveExternalLinkTitle(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	assertExternalLinkLocaleHead(t, fixture, locale.Ukrainian, "Original", 1)
	assertExternalLinkLocaleSharedHead(t, fixture)

	var noRevision pgtype.UUID

	params.ExpectedRevisionID, params.ExpectedVersion = noRevision, 0
	params.Locale = string(locale.German)
	params.CommandID, params.ChangeID, params.RevisionID = newAuthorSQLID(t), newAuthorSQLID(t), newAuthorSQLID(t)

	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = $1", params.Locale)
	require.NoError(t, err)
	_, err = queries.SaveExternalLinkTitle(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = true WHERE code = $1", params.Locale)
	require.NoError(t, err)

	added, err := queries.SaveExternalLinkTitle(ctx, params)
	require.NoError(t, err)
	assert.EqualValues(t, 1, added.RowVersion)

	_, err = queries.SaveExternalLinkTitle(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestExternalLinkWriteQueriesEditCanonicalTarget(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newExternalLinkLocalesFixture(t)
	owner := fixture.database.connection
	other, err := insertExternalLinkSchema(ctx, owner, externalLinkRestoreTarget)
	require.NoError(t, err)

	queries := sqlgen.New(owner)
	params := sqlgen.EditExternalLinkTargetParams{
		LinkID: fixture.shared.linkID, TargetUrl: externalLinkRestoreTarget,
		ExpectedRevisionID: fixture.shared.revisionID, ExpectedVersion: 1,
		ActorID:   externalLinkCreateSQLParams(t, externalLinkLocaleTarget).ActorID,
		CommandID: newAuthorSQLID(t), ChangeID: newAuthorSQLID(t), RevisionID: newAuthorSQLID(t),
	}
	require.NotEqual(t, other.linkID, params.LinkID)
	_, err = queries.EditExternalLinkTarget(ctx, params)
	requireJobSQLState(t, err, "23505")
	assertExternalLinkLocaleSharedHead(t, fixture)

	params.TargetUrl = "https://example.com/new-link-target"

	saved, err := queries.EditExternalLinkTarget(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, params.RevisionID, saved.ID)
	assert.Equal(t, params.TargetUrl, saved.TargetUrl)
	assert.EqualValues(t, 2, saved.RowVersion)
	assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 1)
}
