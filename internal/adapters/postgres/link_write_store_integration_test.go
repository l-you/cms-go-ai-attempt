//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkWriteStoreCommitsScopedChangesUnderAPIRole(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	creation, scope := externalLinkStoreFixture(ctx, t, fixture)
	created, err := creation.Create(ctx, scope,
		externalLinkStoreRequest(t, sharedFixtureCommandID(t), externalLinkSQLTarget, externalLinkSQLTitle))
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewExternalLinkWriteService(postgres.NewExternalLinkWriteStore(pool))
	require.NoError(t, err)

	target := content.ExternalLinkWriteTarget{
		LinkID: created.ExternalLinkID, Locale: "", ExpectedRevisionID: created.GlobalRevisionID, ExpectedVersion: 1,
	}
	destination, err := content.NewExternalLinkTarget("https://example.com/edited-under-api-role")
	require.NoError(t, err)
	edit, err := content.NewExternalLinkTargetEdit(sharedFixtureCommandID(t), target, destination)
	require.NoError(t, err)
	edited, err := service.Apply(ctx, scope, edit)
	databaseError, _ := errors.AsType[*pgconn.PgError](err)
	require.NoError(t, err, "owned fixture PostgreSQL diagnostic: %v", databaseError)
	assert.EqualValues(t, 2, edited.Head.Version)

	title, err := content.NewExternalLinkTranslation(locale.German, externalLinkSQLTitle)
	require.NoError(t, err)
	add, err := content.NewExternalLinkLocaleAdd(sharedFixtureCommandID(t), created.ExternalLinkID, title)
	require.NoError(t, err)
	added, err := service.Apply(ctx, scope, add)
	require.NoError(t, err)
	assert.EqualValues(t, 1, added.Head.Version)

	assertRetiredLinkWriteReplay(ctx, t, service, scope, edited, add, added)
}

func assertRetiredLinkWriteReplay(
	ctx context.Context, t *testing.T, service *application.ExternalLinkWriteService, scope *application.AuthScope,
	edited application.ExternalLinkWriteReceipt, add content.ExternalLinkWrite, added application.ExternalLinkWriteReceipt,
) {
	t.Helper()

	target := content.ExternalLinkWriteTarget{
		LinkID: edited.LinkID, Locale: "", ExpectedRevisionID: edited.Head.RevisionID, ExpectedVersion: edited.Head.Version,
	}
	retire, err := content.NewExternalLinkRetire(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	retired, err := service.Apply(ctx, scope, retire)
	require.NoError(t, err)
	assert.True(t, retired.Retired)
	assert.EqualValues(t, 3, retired.Head.Version)

	replayed, err := service.Apply(ctx, scope, add)
	require.NoError(t, err)
	assert.Equal(t, added, replayed)
}
