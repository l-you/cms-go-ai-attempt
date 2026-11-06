//go:build integration

package postgres_test

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorTranslationNoOpKeepsHeadAndReplays(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	create, scope := authorCreationStore(ctx, t, fixture)
	initial := authorCreationRequest(t, "Unchanged author", identifier.ID{}, identifier.ID{})
	created, err := create.Create(ctx, scope, initial)
	require.NoError(t, err)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewAuthorTranslationService(postgres.NewAuthorTranslationStore(pool))
	require.NoError(t, err)

	target := content.AuthorTranslationTarget{
		AuthorID: created.AuthorID, Locale: locale.English,
		ExpectedRevisionID: created.LocaleRevisionID, ExpectedVersion: 1,
	}
	unchanged := fixtureAuthorTranslationEdit(t, target, "Author name")
	first, err := service.Apply(ctx, scope, unchanged)
	require.NoError(t, err)
	assert.Equal(t, application.AuthorHead{RevisionID: created.LocaleRevisionID, Version: 1}, first.Head)
	assertNoOpAuthorTranslationState(t, fixture, created)

	empty := ""
	text, err := content.NewAuthorTranslation(locale.English, "Author name", &empty)
	require.NoError(t, err)
	conflicting, err := content.NewAuthorTranslationEdit(unchanged.CommandID(), target, text)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, conflicting)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	commandID, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	changed, err := content.NewAuthorTranslationEdit(commandID, target, text)
	require.NoError(t, err)
	second, err := service.Apply(ctx, scope, changed)
	require.NoError(t, err)
	assert.EqualValues(t, 2, second.Head.Version)

	replayed, err := service.Apply(ctx, scope, unchanged)
	require.NoError(t, err)
	assert.Equal(t, first, replayed)
}

func assertNoOpAuthorTranslationState(t *testing.T, fixture apiRoleFixture, created application.AuthorCreationReceipt) {
	t.Helper()

	var revisions, changes, audits, receipts, projections int

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.author_translation_revisions WHERE author_id = $1),
        (SELECT count(*) FROM public.metadata_changes WHERE subject_kind = 1),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 5 AND target_author_id = $1),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 5 AND result_author_id = $1),
        (SELECT count(*) FROM public.search_documents WHERE subject_id = $1 AND author_locale_revision_id = $2)`,
		created.AuthorID.String(), created.LocaleRevisionID.String()).
		Scan(&revisions, &changes, &audits, &receipts, &projections)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 1, 0, 1, 1}, []int{revisions, changes, audits, receipts, projections})
}

func TestAuthorTranslationNoOpCannotMaskNewRevision(t *testing.T) {
	t.Parallel()

	database, initial := createAuthorForTranslationSQL(t)
	transaction, err := database.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	command := authorTranslationSQLParams(t, initial, 1)
	digest := sha256.Sum256([]byte("changed translation falsely completed as unchanged"))
	err = queries.ClaimAuthorTranslation(t.Context(), sqlgen.ClaimAuthorTranslationParams{
		ActorID: command.ActorID, CommandID: command.CommandID, RequestHash: digest[:],
	})
	require.NoError(t, err)
	changed, err := queries.SaveAuthorTranslationRevision(t.Context(), command)
	require.NoError(t, err)
	require.False(t, changed.Unchanged)
	updated, err := queries.CompleteUnchangedAuthorTranslation(t.Context(),
		sqlgen.CompleteUnchangedAuthorTranslationParams{
			ActorID: command.ActorID, CommandID: command.CommandID,
			AuthorID: command.AuthorID, RevisionID: changed.RevisionID,
		})
	require.NoError(t, err)
	require.EqualValues(t, 1, updated)

	var failure *pgconn.PgError

	err = transaction.Commit(t.Context())
	require.ErrorAs(t, err, &failure)
	assert.Equal(t, "23514", failure.Code)
	assert.Equal(t, "invalid unchanged author translation receipt", failure.Message)
}
