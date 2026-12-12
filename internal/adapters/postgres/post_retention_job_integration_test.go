//go:build integration

package postgres_test

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const pruneClaimedPostSQL = "SELECT public.prune_claimed_post_autosaves($1::uuid, $2::uuid, $3::integer)"

func TestPostRetentionJobRejectsLostLeaseAndDirectDeletes(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	previous := appendRetentionAutosaves(ctx, t, owner, draft.PostID, draft.ExpectedLocaleRevisionID, 52,
		pgtype.UUID{Bytes: [16]byte{}, Valid: false})
	require.NotEqual(t, draft.ExpectedLocaleRevisionID, previous)

	jobID := queueRetentionFixture(t, owner, draft.PostID, draft.Locale)
	lease := claimRetentionFixture(t, owner)
	require.Equal(t, jobID, lease.JobID.String())
	_, err := fixture.connection.Exec(ctx, pruneClaimedPostSQL, jobID, lease.OwnerID.String(), lease.Attempt)
	requireJobSQLState(t, err, "42501")

	runAsRetentionWorker(t, owner, func(transaction pgx.Tx) {
		var removed int

		require.NoError(t, transaction.QueryRow(ctx, pruneClaimedPostSQL, jobID, lease.JobID.String(), lease.Attempt).
			Scan(&removed))
		require.Equal(t, -1, removed)
		require.NoError(t, transaction.QueryRow(ctx, pruneClaimedPostSQL, jobID, lease.OwnerID.String(), lease.Attempt).
			Scan(&removed))
		require.Equal(t, 2, removed)
	})

	runAsRetentionWorker(t, owner, func(transaction pgx.Tx) {
		var removed int

		require.NoError(t, transaction.QueryRow(ctx, pruneClaimedPostSQL, jobID, lease.OwnerID.String(), lease.Attempt).
			Scan(&removed))
		require.Zero(t, removed)

		negative, err := transaction.Begin(ctx)
		require.NoError(t, err)
		_, err = negative.Exec(ctx, "DELETE FROM public.post_translation_revisions WHERE id = $1", previous)
		requireJobSQLState(t, err, "42501")
		require.NoError(t, negative.Rollback(ctx))
	})
}

func queueRetentionFixture(t *testing.T, owner *pgx.Conn, post pgtype.UUID, code string) string {
	t.Helper()

	ids := retentionJobIDs(t.Context(), t, owner, post, code, 1)
	require.Len(t, ids, 1)

	return ids[0]
}

func claimRetentionFixture(t *testing.T, owner *pgx.Conn) jobs.LeaseSnapshot {
	t.Helper()

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(owner).Claim(t.Context(), jobs.PrunePostAutosaves, duration)
	require.NoError(t, err)
	require.True(t, found)

	return lease.Snapshot()
}

func runAsRetentionWorker(t *testing.T, owner *pgx.Conn, check func(pgx.Tx)) {
	t.Helper()

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	name := pgx.Identifier{"retention_fixture_" + strings.ToLower(rand.Text())}.Sanitize()
	_, err = transaction.Exec(ctx, "CREATE ROLE "+name+" NOLOGIN NOSUPERUSER NOINHERIT")
	require.NoError(t, err)

	template, err := os.ReadFile("../../../db/roles/post-retention-worker.sql")
	require.NoError(t, err)

	statement := strings.ReplaceAll(string(template), `:"worker_role"`, name)
	_, err = transaction.Exec(ctx, statement)
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, "SET LOCAL ROLE "+name)
	require.NoError(t, err)

	check(transaction)

	_, err = transaction.Exec(ctx, "RESET ROLE; REVOKE EXECUTE ON FUNCTION "+
		"public.prune_claimed_post_autosaves(uuid, uuid, integer), public.claim_post_retention_job(integer), "+
		"public.renew_post_retention_job(uuid, uuid, integer, integer) FROM "+name+
		"; REVOKE SELECT (version, applied, total, error) ON atlas_schema_revisions.atlas_schema_revisions FROM "+name+
		"; REVOKE USAGE ON SCHEMA public, atlas_schema_revisions FROM "+name+"; DROP ROLE "+name)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(ctx))
}

func TestPostRetentionJobReclaimsAnInterruptedBatch(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	appendRetentionAutosaves(ctx, t, owner, draft.PostID, draft.ExpectedLocaleRevisionID, 52,
		pgtype.UUID{Bytes: [16]byte{}, Valid: false})

	jobID := queueRetentionFixture(t, owner, draft.PostID, draft.Locale)
	duration, err := jobs.NewLeaseDuration(3 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(owner).Claim(ctx, jobs.PrunePostAutosaves, duration)
	require.NoError(t, err)
	require.True(t, found)

	first := lease.Snapshot()

	var removed int

	err = owner.QueryRow(ctx, pruneClaimedPostSQL, jobID, first.OwnerID.String(), first.Attempt).Scan(&removed)
	require.NoError(t, err)
	require.Equal(t, 2, removed)

	_, err = owner.Exec(ctx, "SELECT pg_sleep_until($1::timestamptz)", first.ExpiresAt)
	require.NoError(t, err)

	second := claimRetentionFixture(t, owner)
	require.Equal(t, first.Attempt+1, second.Attempt)
	require.NotEqual(t, first.OwnerID, second.OwnerID)

	err = owner.QueryRow(ctx, pruneClaimedPostSQL, jobID, first.OwnerID.String(), first.Attempt).Scan(&removed)
	require.NoError(t, err)
	require.Equal(t, -1, removed)
	err = owner.QueryRow(ctx, pruneClaimedPostSQL, jobID, second.OwnerID.String(), second.Attempt).Scan(&removed)
	require.NoError(t, err)
	require.Zero(t, removed)
}

func TestPostRetentionJobValidatesLocaleAndCoalescesActiveScope(t *testing.T) {
	t.Parallel()

	fixture, draft, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection

	_, err := owner.Exec(ctx, `INSERT INTO public.jobs (id, job_kind, semantic_key, payload)
		VALUES (uuidv7(), 12, $1::uuid::text || ':en-us',
			jsonb_build_object('postId', $1::uuid, 'locale', 'en-us'))`, draft.PostID)
	requireJobSQLState(t, err, "23514")

	var absent pgtype.UUID

	appendRetentionAutosaves(ctx, t, owner, draft.PostID, draft.ExpectedLocaleRevisionID, 50, absent)
	job := queueRetentionFixture(t, owner, draft.PostID, draft.Locale)
	_, err = owner.Exec(ctx, `INSERT INTO public.jobs (id, job_kind, semantic_key, payload)
		SELECT uuidv7(), job_kind, semantic_key, payload FROM public.jobs WHERE id = $1`, job)
	requireJobSQLState(t, err, "23505")
}

func TestPostRetentionJobMigrationPreservesQueuedIdentity(t *testing.T) {
	t.Parallel()

	fixture := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostSearch)
	for range 3 {
		applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	}

	requireAuthorFixtureSchema(t, fixture.connection, "20261113001600")
	jobID := insertIdentityJob(t, fixture.connection)
	applyAcceptanceMigrations(t, fixture.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, fixture.connection, "20261113001700")

	duration, err := jobs.NewLeaseDuration(30 * time.Second)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(fixture.connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, jobID, lease.Snapshot().JobID.String())
}
