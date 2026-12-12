//go:build integration

package postgres_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

const retireReferencedPostSQL = "UPDATE public.posts SET deleted_at = updated_at WHERE id = $1"

const addReferenceToPostSQL = `INSERT INTO public.translation_revision_links
	(revision_id, position, reference_count, target_post_id) VALUES ($2, 0, 1, $1)`

func TestPostDeleteReferenceFence(t *testing.T) {
	t.Parallel()

	t.Run("reference commits first", func(t *testing.T) {
		t.Parallel()

		assertPostReferenceRace(t, true)
	})
	t.Run("deletion commits first", func(t *testing.T) {
		t.Parallel()

		assertPostReferenceRace(t, false)
	})
}

func assertPostReferenceRace(t *testing.T, referenceFirst bool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()

	fixture := newPostRevisionFixture(t)
	target, _ := insertPostRevision(t, fixture.transaction)
	require.NoError(t, fixture.transaction.Commit(ctx))

	owner := fixture.database.connection
	second := apiRoleConnection(t, fixture.database.address)
	observer := apiRoleConnection(t, fixture.database.address)
	winner, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = winner.Rollback(context.WithoutCancel(ctx)) }()

	loser, err := second.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = loser.Rollback(context.WithoutCancel(ctx)) }()

	reference, deletion := loser, winner
	if referenceFirst {
		reference, deletion = winner, loser
	}

	_, revision := insertPostRevisionWithReferences(t, reference, 1)
	writeReference := func() error {
		_, writeErr := reference.Exec(ctx, addReferenceToPostSQL, target, revision)

		return wrapPostReferenceFixtureError(writeErr)
	}
	deletePost := func() error {
		_, deleteErr := deletion.Exec(ctx, retireReferencedPostSQL, target)

		return wrapPostReferenceFixtureError(deleteErr)
	}

	first, last, expected := deletePost, writeReference, "23503"
	if referenceFirst {
		first, last, expected = writeReference, deletePost, "23001"
	}

	require.NoError(t, first())
	assertReferenceRaceLoser(ctx, t, winner, second, observer, last, expected,
		"translation_revision_links_live_post_target_fk")
	require.NoError(t, loser.Rollback(ctx))
	assertPostReferenceOutcome(ctx, t, observer, target, revision, referenceFirst)
}

func wrapPostReferenceFixtureError(err error) error {
	if err != nil {
		return fmt.Errorf("execute post reference fixture: %w", err)
	}

	return nil
}

func assertReferenceRaceLoser(
	ctx context.Context, t *testing.T, winner pgx.Tx, second, observer *pgx.Conn,
	last func() error, expected, constraint string,
) {
	t.Helper()

	outcome := make(chan error, 1)

	go func() { outcome <- last() }()

	pid := int64(second.PgConn().PID())

	require.Eventually(t, func() bool {
		return postgresBackendWaitingOnLock(ctx, t, observer, pid)
	}, 2*time.Second, 10*time.Millisecond, "the second operation must wait for the first transaction")

	require.NoError(t, winner.Commit(ctx))

	var failure *pgconn.PgError

	select {
	case result := <-outcome:
		require.ErrorAs(t, result, &failure)
	case <-ctx.Done():
		t.Fatal("the second operation did not resolve after commit")
	}

	require.Equal(t, expected, failure.Code)
	require.Equal(t, constraint, failure.ConstraintName)
}

func assertPostReferenceOutcome(
	ctx context.Context, t *testing.T, observer *pgx.Conn, target, revision string, referenceWon bool,
) {
	t.Helper()

	var retired, linkRetained, revisionRetained bool

	err := observer.QueryRow(ctx, `SELECT deleted_at IS NOT NULL,
		EXISTS (SELECT 1 FROM public.translation_revision_links WHERE target_post_id = $1 AND revision_id = $2),
		EXISTS (SELECT 1 FROM public.post_translation_revisions WHERE id = $2)
		FROM public.posts WHERE id = $1`, target, revision).Scan(&retired, &linkRetained, &revisionRetained)
	require.NoError(t, err)
	require.Equal(t, !referenceWon, retired)
	require.Equal(t, referenceWon, linkRetained)
	require.Equal(t, referenceWon, revisionRetained)
}

func TestPostDeleteReferenceGuardPreservesPopulatedUpgrade(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostLiveReferences)
	ctx := t.Context()
	requireAuthorFixtureSchema(t, database.connection, "20261113002200")

	transaction, err := database.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	_, err = transaction.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)

	target, _ := insertPostRevision(t, transaction)
	_, revision := insertPostRevisionWithReferences(t, transaction, 1)
	retired, _ := insertPostRevision(t, transaction)
	_, err = transaction.Exec(ctx, addReferenceToPostSQL, target, revision)
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, retireReferencedPostSQL, retired)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(ctx))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113002300")
	assertPostReferenceOutcome(ctx, t, database.connection, target, revision, true)

	var referenceable bool

	err = database.connection.QueryRow(ctx,
		"SELECT referenceable FROM public.posts WHERE id = $1", retired).Scan(&referenceable)
	require.NoError(t, err)
	require.False(t, referenceable)

	_, err = database.connection.Exec(ctx, retireReferencedPostSQL, target)
	requireJobSQLState(t, err, "23001")

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, database.connection, "20261113002400")
	assertPostReferenceOutcome(ctx, t, database.connection, target, revision, true)
}
