//go:build integration

package ory_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostPublishNativeCompetingEditors(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	first, second := native.createPasswordIdentity(t), native.createPasswordIdentity(t)
	firstSession, secondSession := native.loginNative(t, first), native.loginNative(t, second)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, first, identity.Editor)
	insertIsolatedMapping(t, fixture, second, identity.Editor)
	draftActor := insertIsolatedMapping(t, fixture, native.createPasswordIdentity(t), identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	firstClient := authorCreationHTTP{endpoint: endpoint, token: firstSession.token, origin: "", cookies: nil}
	secondClient := authorCreationHTTP{endpoint: endpoint, token: secondSession.token, origin: "", cookies: nil}
	post := newNativePublishDraft(t, firstClient, actor, "publish-competing")
	transaction, err := fixture.database.admin.Begin(t.Context())
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(t.Context()) }()

	current := stageNativePublishRevision(t, transaction, post, draftActor)
	pendingStale := backgroundNativePublish(t, firstClient, post)
	pendingCurrent := backgroundNativePublish(t, secondClient, current)
	assertPublishRequestsBlocked(t, transaction)
	require.NoError(t, transaction.Commit(t.Context()))

	require.Contains(t, readBackgroundPublish(t, pendingStale), `"code":"STALE_REVISION"`)
	published := readBackgroundPublish(t, pendingCurrent)
	require.Contains(t, published, `"__typename":"PostPublished"`)
	require.Contains(t, published, `"localeRevisionId":"`+current.Revision+`"`)
}

func stageNativePublishRevision(
	t *testing.T, transaction pgx.Tx, post nativePublishDraft, actor string,
) nativePublishDraft {
	t.Helper()

	var draft sqlgen.AppendPostTranslationDraftParams

	ctx := t.Context()
	queries := sqlgen.New(transaction)
	require.NoError(t, queries.LockExternalLinkWriteLocales(ctx))
	require.NoError(t, draft.PostID.Scan(post.ID))
	require.NoError(t, draft.ExpectedRevisionID.Scan(post.Revision))
	require.NoError(t, draft.ActorID.Scan(actor))
	err := transaction.QueryRow(ctx, "SELECT uuidv7() AS revision_id, uuidv7() AS change_id, gen_random_uuid()").
		Scan(&draft.RevisionID, &draft.ChangeID, &draft.CommandID)
	require.NoError(t, err)

	draft.Locale, draft.Slug = string(locale.English), "publish-competing"
	draft.Origin, draft.SaveKind = 1, 2
	draft.TargetPostIds, draft.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
	draft.Title, draft.Content = "New heading", "Updated publication text"
	_, err = queries.AppendPostTranslationDraft(ctx, draft)
	require.NoError(t, err)

	post.Revision = draft.RevisionID.String()

	return post
}

type nativePublishExchange struct {
	reply fixtureReply
	err   error
}

func backgroundNativePublish(
	t *testing.T, client authorCreationHTTP, post nativePublishDraft,
) <-chan nativePublishExchange {
	t.Helper()

	results := make(chan nativePublishExchange, 1)

	ctx := t.Context()
	go func() {
		reply, err := client.exchange(ctx, nativePublishQuery(authorCreateClientID, post, "LOCALE_AND_SHARED"))
		results <- nativePublishExchange{reply: reply, err: err}
	}()

	return results
}

func assertPublishRequestsBlocked(t *testing.T, transaction pgx.Tx) {
	t.Helper()

	ctx := t.Context()

	require.Eventually(t, func() bool {
		_, err := transaction.Exec(ctx, "SELECT pg_stat_clear_snapshot()")
		if err != nil {
			return false
		}

		var count int

		err = transaction.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'
				AND query LIKE '%-- name: LockPostSearchProjection%'`).Scan(&count)

		return err == nil && count == 2
	}, 750*time.Millisecond, 10*time.Millisecond)
}

func readBackgroundPublish(t *testing.T, results <-chan nativePublishExchange) string {
	t.Helper()

	result := <-results
	require.NoError(t, result.err)
	require.Equal(t, http.StatusOK, result.reply.status)

	return string(result.reply.body)
}
