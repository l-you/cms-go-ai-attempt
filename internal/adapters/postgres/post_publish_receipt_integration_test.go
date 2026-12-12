//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const insertPostPublishReceipt = `INSERT INTO public.post_publish_receipts (
	actor_id, command_id, request_hash, post_id, locale, publish_mode, expected_shared_revision_id,
	shared_revision_id, locale_revision_id, first_published_at, request_id
) SELECT change.actor_id, $2, decode(repeat('ab', 32), 'hex'), change.post_id, $3, 2,
	$4, $4, $5, $6, 'test-publish' FROM public.post_changes AS change WHERE change.post_id = $1`

func TestPostPublishReceiptRejectsUnpublishedHeads(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, commandID := postPublishReceiptFixture(t)
	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(ctx) }()

	writePostPublishReceipt(ctx, t, transaction, input, commandID, time.Now())

	var failure *pgconn.PgError

	require.ErrorAs(t, transaction.Commit(ctx), &failure)
	require.Equal(t, "post_publish_receipt_provenance", failure.ConstraintName)
	require.Zero(t, postPublishAuditCount(ctx, t, fixture.database.connection, commandID))
	assertPublishedLocale(ctx, t, fixture, input, false)
}

func TestPostPublishReceiptMatchesPublicationAndAudit(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, commandID := postPublishReceiptFixture(t)
	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(ctx) }()

	result, err := sqlgen.New(transaction).PublishPostPointers(ctx, input)
	require.NoError(t, err)
	writePostPublishReceipt(ctx, t, transaction, input, commandID, result.FirstPublishedAt.Time)
	require.NoError(t, transaction.Commit(ctx))
	assertPublishedLocale(ctx, t, fixture, input, true)
	require.Equal(t, 1, postPublishAuditCount(ctx, t, fixture.database.connection, commandID))

	_, err = fixture.database.connection.Exec(ctx,
		`DELETE FROM public.post_publish_receipts WHERE command_id = $1`, commandID)

	var failure *pgconn.PgError

	require.ErrorAs(t, err, &failure)
	require.Equal(t, "23514", failure.Code)
}

func postPublishReceiptFixture(
	t *testing.T,
) (apiRoleFixture, sqlgen.PublishPostPointersParams, pgtype.UUID) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := newPostCreationServiceFixture(ctx, t, fixture)
	created, err := service.Create(ctx, scope, restrictedPostCreation(t, fixture))
	require.NoError(t, err)

	var commandID pgtype.UUID

	require.NoError(t, fixture.database.connection.QueryRow(ctx, "SELECT uuidv7()").Scan(&commandID))

	return fixture, sqlgen.PublishPostPointersParams{
		PostID:                   pgtype.UUID{Bytes: created.PostID.Bytes(), Valid: true},
		Locale:                   string(locale.English),
		ExpectedSharedRevisionID: pgtype.UUID{Bytes: created.GlobalRevisionID.Bytes(), Valid: true},
		ExpectedLocaleRevisionID: pgtype.UUID{Bytes: created.RevisionID.Bytes(), Valid: true},
		PublishShared:            true,
	}, commandID
}

func writePostPublishReceipt(
	ctx context.Context, t *testing.T, transaction pgx.Tx, input sqlgen.PublishPostPointersParams,
	commandID pgtype.UUID, firstPublishedAt time.Time,
) {
	t.Helper()

	tag, err := transaction.Exec(ctx, insertPostPublishReceipt, input.PostID, commandID, input.Locale,
		input.ExpectedSharedRevisionID, input.ExpectedLocaleRevisionID, firstPublishedAt)
	require.NoError(t, err)
	require.EqualValues(t, 1, tag.RowsAffected())
}

func postPublishAuditCount(ctx context.Context, t *testing.T, conn *pgx.Conn, commandID pgtype.UUID) int {
	t.Helper()

	var count int

	err := conn.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE operation_code = 15 AND action_code = 27 AND command_id = $1
			AND metadata = '{}'::jsonb`, commandID).Scan(&count)
	require.NoError(t, err)

	return count
}

func TestPostPublishReceiptSchemaPreservesExistingPostAcceptance(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostPublish)
	requireAuthorFixtureSchema(t, database.connection, "20261113001200")
	postID := seedPostBeforePublishSchema(t, database.connection)
	before := readPostCreationLedger(t, database.connection, postID)

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113001300")
	require.JSONEq(t, before, readPostCreationLedger(t, database.connection, postID))
}

func seedPostBeforePublishSchema(t *testing.T, conn *pgx.Conn) pgtype.UUID {
	t.Helper()

	ctx := t.Context()
	transaction, err := conn.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)
	post := initialPostParams(t, transaction, insertAuthorSchema(t, transaction, "publish-upgrade-author"))
	queries := sqlgen.New(transaction)
	_, err = queries.CreatePostInitial(ctx, post)
	require.NoError(t, err)
	require.NoError(t, queries.InsertPostCreationReceipt(ctx, sqlgen.InsertPostCreationReceiptParams{
		ActorID: post.ActorID, CommandID: post.CommandID, RequestHash: make([]byte, 32),
		PostID: post.PostID, ChangeID: post.ChangeID, Locale: post.Locale,
		GlobalRevisionID: post.GlobalRevisionID, RevisionID: post.RevisionID, RequestID: "publish-upgrade",
	}))
	require.NoError(t, transaction.Commit(ctx))

	return post.PostID
}

func readPostCreationLedger(t *testing.T, conn *pgx.Conn, postID pgtype.UUID) string {
	t.Helper()

	var ledger string

	err := conn.QueryRow(t.Context(), `SELECT jsonb_build_object('post', to_jsonb(post),
		'receipt', to_jsonb(receipt), 'audit', to_jsonb(audit))::text
		FROM public.posts AS post
		JOIN public.post_creation_receipts AS receipt ON receipt.post_id = post.id
		JOIN public.audit_events AS audit ON audit.target_post_id = post.id AND audit.operation_code = 13
		WHERE post.id = $1`, postID).Scan(&ledger)
	require.NoError(t, err)

	return ledger
}

func TestPostPublishReceiptRollsBackMismatchedPublication(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, commandID := postPublishReceiptFixture(t)
	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	result, err := sqlgen.New(transaction).PublishPostPointers(ctx, input)
	require.NoError(t, err)
	writePostPublishReceipt(ctx, t, transaction, input, commandID, result.FirstPublishedAt.Time.Add(time.Second))
	requireJobSQLState(t, transaction.Commit(ctx), "23514")
	assertPublishedLocale(ctx, t, fixture, input, false)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
	require.Zero(t, postPublishAuditCount(ctx, t, fixture.database.connection, commandID))
}
