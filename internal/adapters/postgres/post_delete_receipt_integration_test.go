//go:build integration

package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

func TestPostDeleteReceiptActivatesAtomicTransition(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	publishUnpublishFixture(ctx, t, owner, english)
	publishUnpublishFixture(ctx, t, owner, ukrainian)
	assertPostSearchDocumentCount(ctx, t, owner, english.PostID, 2)

	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_delete_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned deletion commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_delete_fixture AFTER INSERT ON public.post_delete_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_delete_fixture()`)
	require.NoError(t, err)
	assertRejectedDeleteRestoresRoutes(ctx, t, fixture, english.PostID)
	_, err = owner.Exec(ctx, "DROP TRIGGER reject_delete_fixture ON public.post_delete_receipts")
	require.NoError(t, err)

	_, err = fixture.connection.Exec(ctx, fixturePostDeleteInsert, acceptanceActorID, english.PostID, make([]byte, 32))
	require.NoError(t, err)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
	assertPostSearchDocumentCount(ctx, t, owner, english.PostID, 0)
	assertPostDeletedWithHistory(ctx, t, fixture, english.PostID)

	_, err = fixture.connection.Exec(ctx, "DELETE FROM public.post_slugs WHERE false")
	requireJobSQLState(t, err, "42501")
	_, err = fixture.connection.Exec(ctx, "UPDATE public.posts SET deleted_at = NULL WHERE false")
	requireJobSQLState(t, err, "42501")
}

const fixturePostDeleteInsert = `INSERT INTO public.post_delete_receipts (
	actor_id, command_id, post_id, request_hash, deleted_at, request_id
) SELECT $1, gen_random_uuid(), id, $3, greatest(updated_at, statement_timestamp()), 'delete-test'
FROM public.posts WHERE id = $2`

func assertRejectedDeleteRestoresRoutes(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, postID pgtype.UUID,
) {
	t.Helper()

	transaction, err := fixture.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	_, err = transaction.Exec(ctx, fixturePostDeleteInsert, acceptanceActorID, postID, make([]byte, 32))
	require.NoError(t, err)
	requireJobSQLState(t, transaction.Commit(ctx), "23514")
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")
	assertPostSearchDocumentCount(ctx, t, fixture.database.connection, postID, 2)
}

func assertPostDeletedWithHistory(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, postID pgtype.UUID,
) {
	t.Helper()

	var removed, firstPublicationPreserved bool

	var translations, routes, accepted int

	err := fixture.database.connection.QueryRow(ctx, `SELECT
		deleted_at IS NOT NULL AND published_global_revision_id IS NULL, first_published_at IS NOT NULL,
		(SELECT count(*) FROM public.post_translation_revisions WHERE post_id = $1),
		(SELECT count(*) FROM public.post_slugs WHERE post_id = $1),
		(SELECT count(*) FROM public.audit_events WHERE target_post_id = $1
			AND operation_code = 19 AND action_code = 31 AND metadata = '{}'::jsonb)
		FROM public.posts WHERE id = $1`, postID).Scan(
		&removed, &firstPublicationPreserved, &translations, &routes, &accepted,
	)
	require.NoError(t, err)
	require.True(t, removed)
	require.True(t, firstPublicationPreserved)
	require.Equal(t, 2, translations)
	require.Zero(t, routes)
	require.Equal(t, 1, accepted)
}
