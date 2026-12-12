//go:build integration

package postgres_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkRevisionResolvesExactRestoreSource(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture := authorCreationStoreFixture(t)
	owner := fixture.database.connection
	link, err := insertExternalLinkSchema(ctx, owner, externalLinkSQLTarget)
	require.NoError(t, err)
	initial, err := insertExternalLinkLocale(ctx, owner, link, locale.Ukrainian, externalLinkSQLTitle)
	require.NoError(t, err)
	restored, err := writeExternalLinkLocale(ctx, owner, externalLinkLocaleInput{
		linkID: link.linkID, code: locale.Ukrainian, title: externalLinkSQLTitle, source: initial.changeID,
	})
	require.NoError(t, err)

	linkID, err := identifier.FromBytes(link.linkID.Bytes)
	require.NoError(t, err)
	revisionID, err := identifier.FromBytes(restored.revisionID.Bytes)
	require.NoError(t, err)

	reader := postgres.NewAdminExternalLinkReader(fixture.connection)
	scope := application.ExternalLinkHistoryScope{LinkID: linkID, Locale: locale.Ukrainian}
	snapshot, found, err := reader.FindExternalLinkRevision(ctx, scope, revisionID)
	require.NoError(t, err)
	require.True(t, found)
	require.NotNil(t, snapshot.RestoredFrom)
	require.NotNil(t, snapshot.Translation)
	assert.Equal(t, initial.revisionID.Bytes, snapshot.RestoredFrom.RevisionID.Bytes())
	assert.Equal(t, initial.version, snapshot.RestoredFrom.Version)
	assert.Equal(t, application.MetadataRestore, snapshot.Summary.Action)
	assert.Equal(t, externalLinkSQLTitle, snapshot.Translation.Title())
	assert.Nil(t, snapshot.Shared)

	scope.Locale = locale.English
	_, found, err = reader.FindExternalLinkRevision(ctx, scope, revisionID)
	require.NoError(t, err)
	assert.False(t, found)
}
