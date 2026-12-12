//go:build integration

package ory_test

import (
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostRetentionProcessReclaimsAfterSIGKILL(t *testing.T) {
	t.Parallel()

	fixture, _ := isolateProvisionCMS(t, startOryFixture(t))
	editor := fixture.createPasswordIdentity(t)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	post, _ := seedNativePostDraft(t, fixture, actor)
	owner := fixture.database.admin
	seedRetentionProcessAutosaves(t, owner, post, actor)
	address, role := retentionProcessRole(t, owner)
	ctx := t.Context()
	holder := workerFixtureConnection(t, owner.Config().ConnString())
	transaction, err := holder.Begin(ctx)
	require.NoError(t, err)

	defer rollbackWorkerGrant(t, transaction)

	_, err = transaction.Exec(ctx, "SELECT id FROM public.posts WHERE id = $1 FOR UPDATE", post)
	require.NoError(t, err)

	first := startRetentionProcess(t, address)
	waitRetentionProcessLock(t, owner, role, holder.PgConn().PID())
	killWorkerProcess(t, first)
	require.NoError(t, transaction.Commit(ctx))

	second := startRetentionProcess(t, address)
	assertRetentionProcessReclaimed(t, owner, post)
	require.NoError(t, second.stop(t))
	require.True(t, second.logs.contains("worker.stopped"))
	require.False(t, second.logs.contains(address))
}

func seedRetentionProcessAutosaves(t *testing.T, owner *pgx.Conn, post, actor string) {
	t.Helper()

	ctx := t.Context()
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackWorkerGrant(t, transaction)

	for range 52 {
		_, err := transaction.Exec(ctx, `WITH change AS (
			INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
			VALUES (uuidv7(), $1, $2, gen_random_uuid(), 1, 1) RETURNING id, post_id
		), revision AS (
			INSERT INTO public.post_translation_revisions (id, post_id, locale, change_id, sequence, title, content, slug)
			SELECT uuidv7(), head.post_id, head.locale, change.id, head.draft_sequence + 1,
				'Heading', 'Autosave body', 'initial-draft'
			FROM change JOIN public.post_translations AS head ON head.post_id = change.post_id
			RETURNING id, post_id, locale, sequence
		)
		UPDATE public.post_translations AS head SET draft_revision_id = revision.id, draft_sequence = revision.sequence
		FROM revision WHERE head.post_id = revision.post_id AND head.locale = revision.locale`, post, actor)
		require.NoError(t, err)
	}

	require.NoError(t, transaction.Commit(ctx))
}

func retentionProcessRole(t *testing.T, owner *pgx.Conn) (string, string) {
	t.Helper()

	role, password := createFixtureRole(t, owner, "retention_fixture_")
	template, err := os.ReadFile("../../../db/roles/post-retention-worker.sql")
	require.NoError(t, err)

	statement := strings.ReplaceAll(string(template), `:"worker_role"`, pgx.Identifier{role}.Sanitize())
	_, err = owner.Exec(t.Context(), statement)
	require.NoError(t, err)

	return fixtureDatabaseURL(t, owner.Config().ConnString(), owner.Config().Database, role, password), role
}

func startRetentionProcess(t *testing.T, address string) *nativeWorkerProcess {
	t.Helper()

	return startWorkerProcessMode(t, []string{
		fixtureProductionEnvironment, "CMS_WORKER_DATABASE_URL=" + address,
		"CMS_WORKER_LEASE=900ms", "CMS_WORKER_IDLE_WAIT=20ms", "CMS_WORKER_ERROR_WAIT=40ms",
	}, true)
}

func waitRetentionProcessLock(t *testing.T, owner *pgx.Conn, role string, holder uint32) {
	t.Helper()

	require.Eventually(t, func() bool {
		var blocked bool

		err := owner.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE usename = $1 AND query LIKE '%PruneClaimedPostAutosaves%'
			AND $2::int = ANY(pg_blocking_pids(pid)))`, role, int64(holder)).Scan(&blocked)

		return err == nil && blocked
	}, fixtureCleanupTimeout, fixturePollInterval)
}

func assertRetentionProcessReclaimed(t *testing.T, owner *pgx.Conn, post string) {
	t.Helper()

	require.Eventually(t, func() bool {
		var complete bool

		err := owner.QueryRow(t.Context(), `SELECT EXISTS (
			SELECT 1 FROM public.jobs AS job
			JOIN public.job_attempts AS old ON old.job_id = job.id AND old.attempt_number = 1
			JOIN public.job_attempts AS resumed ON resumed.job_id = job.id AND resumed.attempt_number = 2
			WHERE job.job_kind = 12 AND job.semantic_key = $1::uuid::text || ':en-US'
				AND job.job_state = 3 AND old.outcome = 4 AND resumed.outcome = 3
				AND old.dispatched_at IS NULL AND resumed.dispatched_at IS NULL
		)`, post).Scan(&complete)

		return err == nil && complete
	}, fixtureCleanupTimeout, fixturePollInterval)

	var history int

	err := owner.QueryRow(t.Context(), "SELECT count(*) FROM public.post_translation_revisions WHERE post_id = $1",
		post).Scan(&history)
	require.NoError(t, err)
	require.Equal(t, 51, history)
}

func TestPostRetentionProcessRejectsOwnerAndIdentityConfiguration(t *testing.T) {
	t.Parallel()

	owner := os.Getenv("CMS_TEST_DATABASE_URL")
	process := startRetentionProcess(t, owner)
	require.Eventually(t, func() bool {
		select {
		case <-process.done:
			return true
		default:
			return false
		}
	}, fixtureCleanupTimeout, fixturePollInterval)
	require.Error(t, process.waitError)
	require.True(t, process.logs.contains("worker.failed"))
	require.False(t, process.logs.contains("worker.ready"))

	bad := startWorkerProcessMode(t, []string{
		fixtureProductionEnvironment, "CMS_WORKER_DATABASE_URL=" + owner,
		"CMS_WORKER_ORY_ADMIN_ORIGIN=http://localhost:4434",
	}, true)

	require.Eventually(t, func() bool {
		select {
		case <-bad.done:
			return true
		default:
			return false
		}
	}, fixtureCleanupTimeout, fixturePollInterval)
	require.Error(t, bad.waitError)
	require.True(t, bad.logs.contains("worker.configuration_failed"))
	require.False(t, bad.logs.contains(owner))
}
