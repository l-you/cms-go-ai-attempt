//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostUnpublishRestrictedStoreKeepsExactReceipt(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, input, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	published := publishUnpublishFixture(ctx, t, owner, input)
	_, scope := newPostCreationServiceFixture(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostUnpublishService(postgres.NewPostUnpublishStore(pool))
	require.NoError(t, err)

	target := content.PostUnpublishTarget{
		PostID: restoreStoreFixtureID(t, input.PostID), Locale: locale.English,
		SharedRevisionID: restoreStoreFixtureID(t, published.PublishedGlobalRevisionID),
		LocaleRevisionID: restoreStoreFixtureID(t, published.PublishedRevisionID),
	}
	command, err := content.NewPostUnpublish(sharedFixtureCommandID(t), target)
	require.NoError(t, err)

	assertUnpublishStoreCommitFailure(ctx, t, fixture, service, scope, command)

	saved, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, target.LocaleRevisionID, saved.LocaleRevisionID)
	require.Equal(t, published.FirstPublishedAt.Time, saved.FirstPublishedAt)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
	assertPostSearchDocumentCount(ctx, t, owner, input.PostID, 0)
	assertUnpublishAuditCount(ctx, t, owner, command, 1)

	newCommand, err := content.NewPostUnpublish(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, newCommand)
	require.ErrorIs(t, err, application.ErrPostDraftStale)

	publishUnpublishFixture(ctx, t, owner, input)
	replayed, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, saved, replayed)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")
	assertUnpublishAuditCount(ctx, t, owner, command, 1)

	assertUnpublishReplayAuthority(ctx, t, owner, service, scope, command)
}

func assertUnpublishReplayAuthority(
	ctx context.Context, t *testing.T, owner *pgx.Conn, service *application.PostUnpublishService,
	scope *application.AuthScope, command content.PostUnpublish,
) {
	t.Helper()

	target := command.Target()
	target.Locale = locale.Ukrainian
	conflict, err := content.NewPostUnpublish(command.CommandID(), target)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, conflict)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	_, err = owner.Exec(ctx, "UPDATE public.cms_users SET active = false WHERE id = $1", acceptanceActorID)
	require.NoError(t, err)
	_, err = service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
}

func assertUnpublishStoreCommitFailure(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, service *application.PostUnpublishService,
	scope *application.AuthScope, command content.PostUnpublish,
) {
	t.Helper()

	owner := fixture.database.connection
	_, err := owner.Exec(ctx, `CREATE FUNCTION public.reject_post_unpublish_fixture() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned unpublish commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_post_unpublish_fixture AFTER INSERT ON public.post_unpublish_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_post_unpublish_fixture()`)
	require.NoError(t, err)

	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostUnpublishUnavailable)
	require.Zero(t, receipt)
	assertUnpublishAuditCount(ctx, t, owner, command, 0)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")
	assertPostSearchDocumentCount(ctx, t, owner, sqlPublishFixtureID(command.Target().PostID), 1)

	_, err = owner.Exec(ctx, "DROP TRIGGER reject_post_unpublish_fixture ON public.post_unpublish_receipts")
	require.NoError(t, err)
}

func assertUnpublishAuditCount(
	ctx context.Context, t *testing.T, owner *pgx.Conn, command content.PostUnpublish, expected int,
) {
	t.Helper()

	var count int

	err := owner.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE operation_code = 17 AND action_code = 29 AND command_id = $1 AND metadata = '{}'::jsonb`,
		sqlPublishFixtureID(command.CommandID())).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, expected, count)
}

func TestPostUnpublishReceiptRejectsMissingTransition(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection
	published := publishUnpublishFixture(ctx, t, owner, input)
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	_, err = queries.UnpublishPostLocale(ctx, sqlgen.UnpublishPostLocaleParams{
		PostID: input.PostID, Locale: input.Locale, ExpectedSharedRevisionID: published.PublishedGlobalRevisionID,
		ExpectedPublishedRevisionID: published.PublishedRevisionID,
	})
	require.NoError(t, err)

	_, err = transaction.Exec(ctx, `INSERT INTO public.post_unpublish_receipts (
		actor_id, command_id, request_hash, post_id, locale, shared_revision_id, locale_revision_id,
		first_published_at, withdrawal_id, request_id
	) VALUES ($1, gen_random_uuid(), $2, $3, $4, $5, $6, $7, uuidv7(), 'wrong-withdrawal')`,
		acceptanceActorID, make([]byte, 32), input.PostID, input.Locale, published.PublishedGlobalRevisionID,
		published.PublishedRevisionID, published.FirstPublishedAt)
	require.NoError(t, err)
	requireJobSQLState(t, transaction.Commit(ctx), "23514")
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")
}

func TestPostUnpublishAuditRequiresAcceptedReceipt(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	_, err := fixture.database.connection.Exec(t.Context(), `INSERT INTO public.audit_events (
		id, actor_id, operation_code, action_code, target_type, target_post_id, command_id, request_id, metadata
	) VALUES (uuidv7(), $1, 17, 29, 6, $2, gen_random_uuid(), 'orphan-withdrawal', '{}'::jsonb)`,
		acceptanceActorID, input.PostID)
	requireJobSQLState(t, err, "23514")
}

func TestPostUnpublishReceiptKeepsHistoricalAutosave(t *testing.T) {
	t.Parallel()

	fixture, input, _ := postPublishReceiptFixture(t)
	ctx := t.Context()
	owner := fixture.database.connection

	var absent pgtype.UUID

	input.ExpectedLocaleRevisionID = appendRetentionAutosaves(ctx, t, owner, input.PostID,
		input.ExpectedLocaleRevisionID, 1, absent)
	published := publishUnpublishFixture(ctx, t, owner, input)
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer rollbackProvisionWriter(t, transaction)

	queries := sqlgen.New(transaction)
	saved, err := queries.UnpublishPostLocale(ctx, sqlgen.UnpublishPostLocaleParams{
		PostID: input.PostID, Locale: input.Locale, ExpectedSharedRevisionID: published.PublishedGlobalRevisionID,
		ExpectedPublishedRevisionID: published.PublishedRevisionID,
	})
	require.NoError(t, err)
	_, err = transaction.Exec(ctx, `INSERT INTO public.post_unpublish_receipts (
		actor_id, command_id, request_hash, post_id, locale, shared_revision_id, locale_revision_id,
		first_published_at, withdrawal_id, request_id
	) VALUES ($1, gen_random_uuid(), $2, $3, $4, $5, $6, $7, $8, 'retained-withdrawal')`,
		acceptanceActorID, make([]byte, 32), input.PostID, input.Locale, published.PublishedGlobalRevisionID,
		published.PublishedRevisionID, published.FirstPublishedAt, saved.WithdrawalID)
	require.NoError(t, err)
	require.NoError(t, transaction.Commit(ctx))

	input.ExpectedLocaleRevisionID = appendRetentionAutosaves(ctx, t, owner, input.PostID,
		input.ExpectedLocaleRevisionID, 51, absent)
	publishUnpublishFixture(ctx, t, owner, input)

	var removed int

	err = owner.QueryRow(ctx, prunePostAutosavesSQL, input.PostID, input.Locale, 100).Scan(&removed)
	require.NoError(t, err)
	require.Equal(t, 1, removed)

	historical, err := sqlgen.New(owner).ReadPostLocaleHistorySnapshot(ctx, sqlgen.ReadPostLocaleHistorySnapshotParams{
		PostID: input.PostID, Locale: input.Locale, RevisionID: published.PublishedRevisionID,
	})
	require.NoError(t, err)
	require.EqualValues(t, 2, historical.Sequence)
}

func TestPostUnpublishRestrictedStoreRejectsDisabledLocale(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture, english, _ := postPublishReceiptFixture(t)
	owner := fixture.database.connection
	ukrainian := seedPostSearchSecondLocale(ctx, t, owner, english)
	publishUnpublishFixture(ctx, t, owner, english)
	published := publishUnpublishFixture(ctx, t, owner, ukrainian)

	_, scope := newPostCreationServiceFixture(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostUnpublishService(postgres.NewPostUnpublishStore(pool))
	require.NoError(t, err)

	target := content.PostUnpublishTarget{
		PostID: restoreStoreFixtureID(t, ukrainian.PostID), Locale: locale.Ukrainian,
		SharedRevisionID: restoreStoreFixtureID(t, published.PublishedGlobalRevisionID),
		LocaleRevisionID: restoreStoreFixtureID(t, published.PublishedRevisionID),
	}
	command, err := content.NewPostUnpublish(sharedFixtureCommandID(t), target)
	require.NoError(t, err)

	_, err = owner.Exec(ctx, "UPDATE public.locales SET enabled = false WHERE code = $1", ukrainian.Locale)
	require.NoError(t, err)

	receipt, err := service.Apply(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrPostDraftNotFound)
	require.Zero(t, receipt)
	assertUnpublishAuditCount(ctx, t, owner, command, 0)
	assertPostSearchDocumentCount(ctx, t, owner, ukrainian.PostID, 2)
}
