//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestExternalLinkStoreCommitsAndReplaysThroughAPIRole(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := externalLinkStoreFixture(ctx, t, fixture)
	command := sharedFixtureCommandID(t)
	request := externalLinkStoreRequest(t, command, externalLinkSQLTarget, externalLinkSQLTitle)
	receipt, err := service.Create(ctx, scope, request)
	require.NoError(t, err)
	assertExternalLinkStoreReceipt(ctx, t, fixture, request, receipt)

	replay := externalLinkStoreRequest(t, command, "HTTPS://EXAMPLE.COM:00443/sql-create", externalLinkSQLTitle)
	repeated, err := service.Create(ctx, scope, replay)
	require.NoError(t, err)
	assert.Equal(t, receipt, repeated)

	changed := externalLinkStoreRequest(t, command, externalLinkSQLTarget, "Changed link title")
	_, err = service.Create(ctx, scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	duplicate := externalLinkStoreRequest(t, sharedFixtureCommandID(t), externalLinkSQLTarget, externalLinkSQLTitle)
	_, err = service.Create(ctx, scope, duplicate)
	require.ErrorIs(t, err, application.ErrExternalLinkTargetTaken)
	requireExternalLinkAcceptanceRows(t, fixture.database, 7)

	_, err = fixture.database.connection.Exec(ctx,
		"UPDATE public.cms_users SET active = false WHERE id = $1", acceptanceActorID)
	require.NoError(t, err)
	denied, err := service.Create(ctx, scope, request)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, denied)
}

func externalLinkStoreFixture(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.ExternalLinkCreationService, *application.AuthScope) {
	t.Helper()

	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewExternalLinkCreationService(postgres.NewExternalLinkCreationStore(pool))
	require.NoError(t, err)

	return service, scope
}

func externalLinkStoreRequest(t *testing.T, command identifier.ID, raw, title string) content.ExternalLinkCreation {
	t.Helper()

	target, err := content.NewExternalLinkTarget(raw)
	require.NoError(t, err)
	translation, err := content.NewExternalLinkTranslation(locale.Ukrainian, title)
	require.NoError(t, err)
	request, err := content.NewExternalLinkCreation(command, target, translation)
	require.NoError(t, err)

	return request
}

func assertExternalLinkStoreReceipt(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
	request content.ExternalLinkCreation, receipt application.ExternalLinkCreationReceipt,
) {
	t.Helper()

	var actor pgtype.UUID

	require.NoError(t, actor.Scan(acceptanceActorID))

	hash, err := request.Fingerprint()
	require.NoError(t, err)
	stored, err := sqlgen.New(fixture.connection).ReadExternalLinkCreationReceipt(ctx,
		sqlgen.ReadExternalLinkCreationReceiptParams{
			ActorID: actor, CommandID: pgtype.UUID{Bytes: request.CommandID().Bytes(), Valid: true},
		})
	require.NoError(t, err)
	assert.Equal(t, hash[:], stored.RequestHash)
	assert.Equal(t, pgtype.UUID{Bytes: receipt.ExternalLinkID.Bytes(), Valid: true}, stored.ResultExternalLinkID)
	assert.Equal(t, pgtype.UUID{Bytes: receipt.GlobalRevisionID.Bytes(), Valid: true},
		stored.ResultExternalLinkGlobalRevisionID)
	assert.Equal(t, pgtype.UUID{Bytes: receipt.LocaleRevisionID.Bytes(), Valid: true},
		stored.ResultExternalLinkLocaleRevisionID)
}
