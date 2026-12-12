//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

func TestMediaBlobDeletionSchedulesLastRetirement(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	first := seedMediaTextSubject(t, owner)
	second := seedMediaWithoutPostReference(t, owner, first)

	_, err := fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), first)
	require.NoError(t, err)
	require.Equal(t, 0, countBlobDeletionJobs(t, fixture, first))

	_, err = fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), second)
	require.NoError(t, err)
	require.Equal(t, 1, countBlobDeletionJobs(t, fixture, first))

	var delaySeconds int64

	err = owner.QueryRow(t.Context(), `SELECT extract(epoch FROM (next_run_at-created_at))::bigint
		FROM public.jobs WHERE job_kind=7 AND job_state=1`).Scan(&delaySeconds)
	require.NoError(t, err)
	require.EqualValues(t, (24*time.Hour)/time.Second, delaySeconds)

	third := seedMediaWithoutPostReference(t, owner, first)
	require.Equal(t, 0, countBlobDeletionJobs(t, fixture, first))
	_, err = fixture.connection.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), third)
	require.NoError(t, err)
	require.Equal(t, 1, countBlobDeletionJobs(t, fixture, first))
}

func countBlobDeletionJobs(t *testing.T, fixture apiRoleFixture, medium string) int {
	t.Helper()

	var count int

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT count(*) FROM public.jobs
		WHERE job_kind=7 AND job_state IN (1,2)
			AND semantic_key=(SELECT blob_id::text FROM public.media WHERE id=$1)`, medium).Scan(&count)
	require.NoError(t, err)

	return count
}

func TestMediaBlobDeletionSerializesRegistration(t *testing.T) {
	t.Parallel()

	for _, retirementFirst := range []bool{true, false} {
		name := "registration first"
		if retirementFirst {
			name = "retirement first"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assertBlobRegistrationRace(t, retirementFirst)
		})
	}
}

func assertBlobRegistrationRace(t *testing.T, retirementFirst bool) {
	t.Helper()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	medium := seedMediaTextSubject(t, owner)
	second := apiRoleConnection(t, fixture.database.address)
	observer := apiRoleConnection(t, fixture.database.address)

	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()

	winner, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, winner)

	loser, err := second.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, loser)

	add := `INSERT INTO public.media (id,blob_id,original_filename,created_by)
		SELECT uuidv7(),blob_id,'race.png',created_by FROM public.media WHERE id=$1`

	first, last := add, deleteMediaFixtureSQL
	if retirementFirst {
		first, last = deleteMediaFixtureSQL, add
	}

	_, err = winner.Exec(ctx, first, medium)
	require.NoError(t, err)
	waitForBlobRace(ctx, t, winner, loser, second, observer, last, medium)

	require.Equal(t, 0, countBlobDeletionJobs(t, fixture, medium))

	var active int

	err = owner.QueryRow(ctx, `SELECT count(*) FROM public.media
		WHERE blob_id=(SELECT blob_id FROM public.media WHERE id=$1) AND deleted_at IS NULL`,
		medium).Scan(&active)
	require.NoError(t, err)
	require.Equal(t, 1, active)
}

func waitForBlobRace(
	ctx context.Context, t *testing.T, winner, loser pgx.Tx,
	connection, observer *pgx.Conn, statement, medium string,
) {
	t.Helper()

	outcome := make(chan error, 1)

	go func() {
		_, err := loser.Exec(ctx, statement, medium)
		outcome <- err
	}()

	require.Eventually(t, func() bool {
		return postgresBackendWaitingOnLock(ctx, t, observer, int64(connection.PgConn().PID()))
	}, 2*time.Second, 10*time.Millisecond)
	require.NoError(t, winner.Commit(ctx))

	select {
	case err := <-outcome:
		require.NoError(t, err)
	case <-ctx.Done():
		t.Fatal("registration/deletion wait did not resolve")
	}

	require.NoError(t, loser.Commit(ctx))
}

func TestMediaBlobDeletionRollback(t *testing.T) {
	t.Parallel()

	fixture := newAPIRoleFixture(t)
	owner := fixture.database.connection
	medium := seedMediaTextSubject(t, owner)
	transaction, err := fixture.connection.Begin(t.Context())
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	_, err = transaction.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), medium)
	require.NoError(t, err)
	require.Equal(t, 0, countBlobDeletionJobs(t, fixture, medium))
	require.NoError(t, transaction.Rollback(t.Context()))
	require.Equal(t, 0, countBlobDeletionJobs(t, fixture, medium))
}

func TestMediaBlobDeletionUpgradesRetiredSharedBlob(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforeBlobSchedule)
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113003600")

	medium := seedMediaTextSubject(t, owner)
	_, err := owner.Exec(t.Context(), mediaDeleteInsert, acceptanceActorID, newAuthorSQLID(t), medium)
	require.NoError(t, err)
	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113003700")

	var jobs int

	err = owner.QueryRow(t.Context(), "SELECT count(*) FROM public.jobs WHERE job_kind=7 AND job_state=1").Scan(&jobs)
	require.NoError(t, err)
	require.Equal(t, 1, jobs)
}
