//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkRestoreQueriesCopyOnlyExactSnapshots(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newExternalLinkLocalesFixture(t)
	owner := fixture.database.connection
	actor := externalLinkCreateSQLParams(t, externalLinkLocaleTarget).ActorID

	var noSource pgtype.UUID

	edited, err := writeExternalLinkLocale(ctx, owner, externalLinkLocaleInput{
		linkID: fixture.shared.linkID, code: locale.English, title: "Changed", source: noSource,
	})
	require.NoError(t, err)

	queries := sqlgen.New(owner)
	ukrainian, err := queries.FindAdminExternalLink(ctx, sqlgen.FindAdminExternalLinkParams{
		ID: fixture.shared.linkID, Locale: string(locale.Ukrainian),
	})
	require.NoError(t, err)

	params := sqlgen.RestoreExternalLinkTranslationParams{
		LinkID: fixture.shared.linkID, Locale: string(locale.Ukrainian), SourceRevisionID: fixture.english.revisionID,
		ExpectedRevisionID: ukrainian.LocaleRevisionID, ExpectedVersion: ukrainian.LocaleVersion.Int64, ActorID: actor,
		CommandID: newAuthorSQLID(t), ChangeID: newAuthorSQLID(t), RevisionID: newAuthorSQLID(t),
	}
	_, err = queries.RestoreExternalLinkTranslation(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	params.Locale = string(locale.English)
	params.ExpectedRevisionID, params.ExpectedVersion = edited.revisionID, edited.version

	restored, err := queries.RestoreExternalLinkTranslation(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, params.RevisionID, restored.ID)
	assert.EqualValues(t, 3, restored.RowVersion)
	assert.Equal(t, "Original", restored.Title)

	_, err = queries.RestoreExternalLinkTranslation(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	assertExternalLinkLocaleHead(t, fixture, locale.Ukrainian, "Original", 1)
	assertExternalLinkLocaleSharedHead(t, fixture)
}

func TestExternalLinkRestoreQueriesRecheckSharedTargetUniqueness(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := newExternalLinkLocalesFixture(t)
	owner := fixture.database.connection

	var noSource pgtype.UUID

	moved, err := writeExternalLinkShared(ctx, owner, externalLinkSharedInput{
		linkID: fixture.shared.linkID, source: noSource, target: externalLinkRestoreTarget,
		action: application.MetadataUpdate, retired: false,
	})
	require.NoError(t, err)
	other, err := insertExternalLinkSchema(ctx, owner, externalLinkLocaleTarget)
	require.NoError(t, err)

	queries := sqlgen.New(owner)
	params := sqlgen.RestoreExternalLinkSharedParams{
		LinkID: moved.linkID, SourceRevisionID: other.revisionID, ExpectedRevisionID: moved.revisionID,
		ExpectedVersion: 2, ActorID: externalLinkCreateSQLParams(t, externalLinkLocaleTarget).ActorID,
		CommandID: newAuthorSQLID(t), ChangeID: newAuthorSQLID(t), RevisionID: newAuthorSQLID(t),
	}
	_, err = queries.RestoreExternalLinkShared(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	params.SourceRevisionID = fixture.shared.revisionID
	_, err = queries.RestoreExternalLinkShared(ctx, params)
	requireJobSQLState(t, err, "23505")
	assertExternalLinkLocaleHead(t, fixture, locale.English, "Original", 1)

	_, err = writeExternalLinkShared(ctx, owner, externalLinkSharedInput{
		linkID: other.linkID, source: noSource, target: "https://example.com/released",
		action: application.MetadataUpdate, retired: false,
	})
	require.NoError(t, err)

	restored, err := queries.RestoreExternalLinkShared(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, params.RevisionID, restored.ID)
	assert.EqualValues(t, 3, restored.RowVersion)
	assert.Equal(t, externalLinkLocaleTarget, restored.TargetUrl)
}
