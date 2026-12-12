//go:build integration

package postgres_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
)

func TestPostRestoreReceiptBindsExactLocalizedSource(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	current := savePostRestoreSource(t, fixture, post)
	params := newReceiptRestoreParams(t, owner, post, current.RevisionID)

	err := commitPostRestoreReceipt(t, owner, params, current.RevisionID)

	var failure *pgconn.PgError

	require.ErrorAs(t, err, &failure)
	require.Equal(t, "post_restore_receipt_provenance", failure.ConstraintName)
	require.Zero(t, postRestoreAuditCount(t, owner, params.CommandID))

	active, err := sqlgen.New(owner).ReadLivePostDraftHead(t.Context(), sqlgen.ReadLivePostDraftHeadParams{
		PostID: post.PostID, Locale: post.Locale,
	})
	require.NoError(t, err)
	require.Equal(t, current.RevisionID, active)

	require.NoError(t, commitPostRestoreReceipt(t, owner, params, params.SourceRevisionID))

	stored, err := sqlgen.New(owner).ReadPostRestoreReceipt(t.Context(), sqlgen.ReadPostRestoreReceiptParams{
		ActorID: params.ActorID, CommandID: params.CommandID,
	})
	require.NoError(t, err)
	require.Equal(t, params.SourceRevisionID, stored.LocaleSourceRevisionID)
	require.Equal(t, params.RevisionID, stored.LocaleRevisionID)
	require.Equal(t, 1, postRestoreAuditCount(t, owner, params.CommandID))
}

func newReceiptRestoreParams(
	t *testing.T, owner *pgx.Conn, post sqlgen.PublishPostPointersParams, expected pgtype.UUID,
) sqlgen.RestorePostTranslationDraftParams {
	t.Helper()

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	generated := draftSQLParams(ctx, t, transaction, post.PostID.String(), expected.String())

	return sqlgen.RestorePostTranslationDraftParams{
		PostID: post.PostID, Locale: post.Locale, ExpectedRevisionID: expected,
		SourceRevisionID: post.ExpectedLocaleRevisionID, RevisionID: generated.RevisionID,
		ChangeID: generated.ChangeID, ActorID: generated.ActorID, CommandID: generated.CommandID,
	}
}

func commitPostRestoreReceipt(
	t *testing.T, owner *pgx.Conn, params sqlgen.RestorePostTranslationDraftParams, claimedSource pgtype.UUID,
) error {
	t.Helper()

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	restored, err := sqlgen.New(transaction).RestorePostTranslationDraft(ctx, params)
	require.NoError(t, err)

	var receipt sqlgen.InsertPostRestoreReceiptParams

	receipt.ActorID, receipt.CommandID, receipt.PostID = params.ActorID, params.CommandID, params.PostID
	receipt.ChangeID, receipt.Sequence = params.ChangeID, restored.Sequence
	receipt.RequestHash, receipt.RequestID = make([]byte, 32), "restore-fixture"
	receipt.Locale = pgtype.Text{String: params.Locale, Valid: true}
	receipt.LocaleSourceRevisionID, receipt.LocaleRevisionID = claimedSource, restored.ID
	err = sqlgen.New(transaction).InsertPostRestoreReceipt(ctx, receipt)
	require.NoError(t, err)

	err = transaction.Commit(ctx)
	if err != nil {
		return fmt.Errorf("commit restore fixture: %w", err)
	}

	return nil
}

func postRestoreAuditCount(t *testing.T, owner *pgx.Conn, commandID pgtype.UUID) int {
	t.Helper()

	var total int

	err := owner.QueryRow(t.Context(), `SELECT count(*) FROM public.audit_events
		WHERE operation_code = 16 AND action_code = 28 AND command_id = $1 AND metadata = '{}'::jsonb`,
		commandID).Scan(&total)
	require.NoError(t, err)

	return total
}

func TestPostRestoreReceiptAcceptsExactSharedSource(t *testing.T) {
	t.Parallel()

	fixture, post, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	current := changeSharedPostBeforeRestore(t, transaction, post)
	generated := draftSQLParams(ctx, t, transaction, post.PostID.String(), post.ExpectedLocaleRevisionID.String())
	params := sqlgen.RestorePostSharedDraftParams{
		PostID: post.PostID, ExpectedRevisionID: current.ID, SourceRevisionID: post.ExpectedSharedRevisionID,
		RevisionID: generated.RevisionID, ChangeID: generated.ChangeID, ActorID: generated.ActorID,
		CommandID: generated.CommandID,
	}
	restored, err := sqlgen.New(transaction).RestorePostSharedDraft(ctx, params)
	require.NoError(t, err)

	var receipt sqlgen.InsertPostRestoreReceiptParams

	receipt.ActorID, receipt.CommandID, receipt.PostID = params.ActorID, params.CommandID, params.PostID
	receipt.ChangeID, receipt.Sequence = params.ChangeID, restored.Sequence
	receipt.RequestHash, receipt.RequestID = make([]byte, 32), "restore-fixture"
	receipt.SharedSourceRevisionID, receipt.SharedRevisionID = params.SourceRevisionID, restored.ID
	err = sqlgen.New(transaction).InsertPostRestoreReceipt(ctx, receipt)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(ctx))
	require.Equal(t, 1, postRestoreAuditCount(t, owner, params.CommandID))

	assertPostRestoreReceiptAndAuditImmutable(t, owner, params)
}

func assertPostRestoreReceiptAndAuditImmutable(
	t *testing.T, owner *pgx.Conn, params sqlgen.RestorePostSharedDraftParams,
) {
	t.Helper()

	ctx := t.Context()
	_, err := owner.Exec(ctx, "DELETE FROM public.post_restore_receipts WHERE actor_id = $1 AND command_id = $2",
		params.ActorID, params.CommandID)
	requireJobSQLState(t, err, "23514")

	_, err = owner.Exec(ctx, `INSERT INTO public.audit_events (
		id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
	) VALUES (uuidv7(), $1, 16, 28, 6, $2, gen_random_uuid(), 'orphan-restore-audit', '{}'::jsonb)`,
		params.ActorID, params.PostID)

	var failure *pgconn.PgError

	require.ErrorAs(t, err, &failure)
	require.Equal(t, "audit_events_post_restore_receipt", failure.ConstraintName)
}

func TestPostRestoreReceiptMigrationPreservesExistingAudit(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostSearch)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113001400")
	postID := seedPostBeforePublishSchema(t, database.connection)
	seedBeforeRestorePublication(t, database.connection, postID)
	before := readBeforeRestoreAudit(t, database.connection, postID)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113001500")
	require.JSONEq(t, before, readBeforeRestoreAudit(t, database.connection, postID))
}

func seedBeforeRestorePublication(t *testing.T, owner *pgx.Conn, postID pgtype.UUID) {
	t.Helper()

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	var input sqlgen.PublishPostPointersParams

	var commandID pgtype.UUID

	input.PostID, input.Locale, input.PublishShared = postID, schemaAuthorEnglish, true
	err = transaction.QueryRow(ctx, `SELECT post.draft_global_revision_id, head.draft_revision_id, uuidv7()
		FROM public.posts AS post JOIN public.post_translations AS head ON head.post_id = post.id
		WHERE post.id = $1 AND head.locale = $2`, postID, input.Locale).
		Scan(&input.ExpectedSharedRevisionID, &input.ExpectedLocaleRevisionID, &commandID)
	require.NoError(t, err)

	var firstPublished pgtype.Timestamptz

	// This fixture runs on older Atlas versions and must use only their columns.
	err = transaction.QueryRow(ctx, `WITH route AS (
		UPDATE public.post_slugs SET is_published = true
		WHERE post_id = $1 AND locale = $2 AND is_draft RETURNING post_id
	), head AS (
		UPDATE public.post_translations SET published_revision_id = draft_revision_id
		FROM route WHERE post_translations.post_id = route.post_id AND locale = $2
		RETURNING post_translations.post_id
	)
	UPDATE public.posts SET published_global_revision_id = draft_global_revision_id,
		first_published_at = GREATEST(created_at, statement_timestamp()),
		updated_at = GREATEST(updated_at, statement_timestamp())
	FROM head WHERE posts.id = head.post_id RETURNING first_published_at`, postID, input.Locale).Scan(&firstPublished)
	require.NoError(t, err)
	writePostPublishReceipt(ctx, t, transaction, input, commandID, firstPublished.Time)
	require.NoError(t, transaction.Commit(ctx))
}

func readBeforeRestoreAudit(t *testing.T, owner *pgx.Conn, postID pgtype.UUID) string {
	t.Helper()

	var ledger string

	var count int

	err := owner.QueryRow(t.Context(), `SELECT count(*), jsonb_agg(to_jsonb(event) ORDER BY operation_code)::text
		FROM public.audit_events AS event WHERE target_post_id = $1 AND operation_code IN (13, 15)`, postID).
		Scan(&count, &ledger)
	require.NoError(t, err)
	require.Equal(t, 2, count)

	return ledger
}
