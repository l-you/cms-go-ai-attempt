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
)

func TestExternalLinkPublicReadUsesOnlyExactEnabledLiveTranslation(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := authorCreationStoreFixture(t)
	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	created := writeExternalLinkSQLBundle(t, transaction, externalLinkCreateSQLParams(t, externalLinkSQLTarget), true)
	require.NoError(t, transaction.Commit(ctx))

	queries := sqlgen.New(fixture.connection)
	params := sqlgen.FindPublicExternalLinkParams{ID: created.ExternalLinkID, Locale: schemaAuthorUkrainian}
	link, err := queries.FindPublicExternalLink(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, params.ID, link.ID)
	assert.Equal(t, externalLinkSQLTarget, link.TargetUrl)
	assert.Equal(t, externalLinkSQLTitle, link.Title)

	missing := params
	missing.Locale = schemaAuthorEnglish
	_, err = queries.FindPublicExternalLink(ctx, missing)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	owner := fixture.database.connection
	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	_, err = queries.FindPublicExternalLink(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)
	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = true WHERE code = 'uk-UA'")
	require.NoError(t, err)

	var noRestoreSource pgtype.UUID

	_, err = writeExternalLinkShared(ctx, owner, externalLinkSharedInput{
		linkID: params.ID, source: noRestoreSource, target: externalLinkSQLTarget,
		action: application.MetadataDelete, retired: true,
	})
	require.NoError(t, err)
	_, err = queries.FindPublicExternalLink(ctx, params)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}
