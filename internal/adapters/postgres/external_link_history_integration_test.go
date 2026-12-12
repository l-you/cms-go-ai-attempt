//go:build integration

package postgres_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkHistoryUsesExactScopeAndCursor(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := authorCreationStoreFixture(t)
	owner := fixture.database.connection
	initial, err := insertExternalLinkSchema(ctx, owner, externalLinkSQLTarget)
	require.NoError(t, err)
	localized, err := insertExternalLinkLocale(ctx, owner, initial, locale.Ukrainian, externalLinkSQLTitle)
	require.NoError(t, err)

	var noSource pgtype.UUID

	retired, err := writeExternalLinkShared(ctx, owner, externalLinkSharedInput{
		linkID: initial.linkID, source: noSource, target: externalLinkSQLTarget,
		action: application.MetadataDelete, retired: true,
	})
	require.NoError(t, err)
	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)

	queries := sqlgen.New(fixture.connection)

	var cursor pgtype.Int8

	params := sqlgen.ListExternalLinkHistoryParams{
		LinkID: initial.linkID, Locale: pgtype.Text{String: "", Valid: false}, BeforeVersion: cursor, PageSize: 1,
	}
	page, err := queries.ListExternalLinkHistory(ctx, params)
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.Equal(t, retired.revisionID, page[0].ID)
	assert.EqualValues(t, application.MetadataDelete, page[0].Action)
	assert.True(t, page[0].CreatedAt.Valid)

	params.BeforeVersion = pgtype.Int8{Int64: page[0].RowVersion, Valid: true}
	page, err = queries.ListExternalLinkHistory(ctx, params)
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.Equal(t, initial.revisionID, page[0].ID)

	params.Locale = pgtype.Text{String: string(locale.Ukrainian), Valid: true}
	params.BeforeVersion = cursor
	page, err = queries.ListExternalLinkHistory(ctx, params)
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.Equal(t, localized.revisionID, page[0].ID)
	assert.EqualValues(t, 1, page[0].RowVersion)

	params.Locale.String = string(locale.English)
	page, err = queries.ListExternalLinkHistory(ctx, params)
	require.NoError(t, err)
	assert.Empty(t, page)
	assertMappedExternalLinkHistory(t, fixture, initial, retired)
}

func assertMappedExternalLinkHistory(t *testing.T, fixture apiRoleFixture, initial, retired externalLinkSchemaRow) {
	t.Helper()

	linkID, err := identifier.FromBytes(initial.linkID.Bytes)
	require.NoError(t, err)

	reader := postgres.NewAdminExternalLinkReader(fixture.connection)
	entries, err := reader.ListExternalLinkHistory(t.Context(), linkID, "", 0, 2)
	require.NoError(t, err)
	require.Len(t, entries, 2)
	assert.Equal(t, retired.revisionID.Bytes, entries[0].Head.RevisionID.Bytes())
	assert.Equal(t, application.MetadataDelete, entries[0].Action)
	assert.Equal(t, initial.revisionID.Bytes, entries[1].Head.RevisionID.Bytes())
	assert.False(t, entries[0].CreatedAt.IsZero())
}
