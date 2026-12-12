//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/markdown"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestSavePostRestrictedStore(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	_, scope := authorCreationStore(ctx, t, fixture)
	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	postID, revisionID := insertPostRevision(t, transaction)
	require.NoError(t, transaction.Commit(ctx))

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostDraftService(postgres.NewPostDraftStore(pool), markdown.References)
	require.NoError(t, err)

	command := restrictedDraftCommand(t, postID, revisionID)
	saved, err := service.Apply(ctx, scope, command)
	databaseError, _ := errors.AsType[*pgconn.PgError](err)
	require.NoError(t, err, "owned fixture PostgreSQL diagnostic: %v", databaseError)
	require.EqualValues(t, 2, saved.Head.Version)

	replay, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, saved, replay)

	_, err = service.Apply(ctx, scope, restrictedDraftCommand(t, postID, revisionID))
	require.ErrorIs(t, err, application.ErrPostDraftStale)

	assertRestrictedDraftStorage(ctx, t, fixture, saved)
	_, err = fixture.connection.Exec(ctx, "DELETE FROM public.post_slugs")
	requireJobSQLState(t, err, "42501")
	assertOrphanPostDraftAuditRejected(ctx, t, fixture, saved.PostID.String())
}

func assertOrphanPostDraftAuditRejected(ctx context.Context, t *testing.T, fixture apiRoleFixture, postID string) {
	t.Helper()

	_, err := fixture.connection.Exec(ctx, `INSERT INTO public.audit_events
		(id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata)
		VALUES (uuidv7(), $1, 12, 24, 6, $2, gen_random_uuid(), 'orphan', '{}'::jsonb)`, acceptanceActorID, postID)
	requireJobSQLState(t, err, "23514")
}

func assertRestrictedDraftStorage(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, saved application.PostDraftReceipt,
) {
	t.Helper()

	var (
		requestID string
		links     int
	)

	err := fixture.database.connection.QueryRow(ctx, `SELECT request_id, (
		SELECT count(*) FROM public.translation_revision_links WHERE revision_id = $1 AND target_post_id = $2
	) FROM public.post_draft_receipts WHERE revision_id = $1`,
		saved.Head.RevisionID.String(), saved.PostID.String()).Scan(&requestID, &links)
	require.NoError(t, err)
	require.NotEmpty(t, requestID)
	require.Equal(t, 1, links)

	var auditCount int

	err = fixture.database.connection.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE operation_code = 12 AND action_code = 24 AND target_post_id = $1
		AND request_id = $2 AND metadata = '{}'::jsonb`, saved.PostID.String(), requestID).Scan(&auditCount)
	require.NoError(t, err)
	require.Equal(t, 1, auditCount)
}

func restrictedDraftCommand(t *testing.T, postID, revisionID string) content.PostDraftCommand {
	t.Helper()

	post, err := identifier.Parse(postID)
	require.NoError(t, err)
	revision, err := identifier.Parse(revisionID)
	require.NoError(t, err)
	translation, err := content.NewPostTranslation(locale.English, "Draft", "[Self](micro_post://"+postID+")")
	require.NoError(t, err)

	var input content.PostDraftInput

	input.PostID, input.ExpectedRevisionID = post, revision
	input.Translation, input.Slug, input.SaveKind = translation, "restricted-draft", content.PostDraftManual

	command, err := content.NewPostDraftCommand(sharedFixtureCommandID(t), input)
	require.NoError(t, err)

	return command
}
