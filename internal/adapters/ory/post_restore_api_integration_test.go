//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

const nativeRestoreCommandID = "880052ae-d32c-4b56-b82d-0dc711080916"

func TestPostRestoreNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	post := newNativePublishDraft(t, client, actor, "restore-native")

	localized := nativePostRestoreQuery(authorCreateClientID, post.ID, post.Revision, post.Revision, ",locale:EN_US")
	require.Contains(t, string(anonymous.reply(t, localized).body), `"code":"UNAUTHENTICATED"`)

	require.Contains(t, string(client.reply(t, localized).body), `"__typename":"CommandConflict"`)

	localized = nativePostRestoreQuery(nativeRestoreCommandID, post.ID, post.Revision, post.Revision, ",locale:EN_US")
	reply := client.reply(t, localized)
	require.Contains(t, string(reply.body), `"__typename":"PostRestored"`)
	require.Contains(t, string(reply.body), fmt.Sprintf(`"sourceRevisionId":%q`, post.Revision))
	require.Contains(t, string(reply.body), `"locale":"EN_US"`)
	require.Contains(t, string(reply.body), `"version":"2"`)
	require.JSONEq(t, string(reply.body), string(client.reply(t, localized).body))

	stale := nativePostRestoreQuery(authorCreateOtherClientID, post.ID, post.Revision, post.Revision, ",locale:EN_US")
	require.Contains(t, string(client.reply(t, stale).body), `"code":"STALE_REVISION"`)

	shared := nativePostRestoreQuery(authorCreateOtherClientID, post.ID, post.Shared, post.Shared, "")
	reply = client.reply(t, shared)
	require.Contains(t, string(reply.body), `"__typename":"PostRestored"`)
	require.Contains(t, string(reply.body), `"locale":null`)
	require.Contains(t, string(reply.body), fmt.Sprintf(`"sourceRevisionId":%q`, post.Shared))

	conflict := nativePostRestoreQuery(authorCreateOtherClientID, post.ID, post.Revision, post.Revision, ",locale:EN_US")
	require.Contains(t, string(client.reply(t, conflict).body), `"__typename":"CommandConflict"`)
}

func nativePostRestoreQuery(command, post, expected, source, scope string) string {
	return fmt.Sprintf(`mutation {
		restorePost(input:{commandId:%q,postId:%q,expectedRevisionId:%q,sourceRevisionId:%q%s}) {
			__typename
			... on PostRestored { postId locale sourceRevisionId revisionId version }
			... on PostRestoreRejected { code }
			... on CommandConflict { conflictCode: code }
		}
	}`, command, post, expected, source, scope)
}

func TestPostRestoreNativeGraphQLWithholdsFailedCommit(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	post := newNativePublishDraft(t, client, actor, "restore-rollback")
	owner := fixture.database.admin
	_, err := owner.Exec(t.Context(), `CREATE FUNCTION public.reject_post_restore_graphql_receipt() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			RAISE EXCEPTION USING ERRCODE = '23514', MESSAGE = 'owned post restore GraphQL commit failure';
		END $$;
		CREATE CONSTRAINT TRIGGER reject_post_restore_graphql_receipt AFTER INSERT ON public.post_restore_receipts
		DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.reject_post_restore_graphql_receipt()`)
	require.NoError(t, err)

	query := nativePostRestoreQuery(nativeRestoreCommandID, post.ID, post.Shared, post.Shared, "")
	reply := client.reply(t, query)
	require.Contains(t, string(reply.body), `"code":"INTERNAL_ERROR"`)
	require.NotContains(t, string(reply.body), "owned post restore GraphQL commit failure")
	require.NotContains(t, string(reply.body), "PostRestored")

	_, err = owner.Exec(t.Context(), "DROP TRIGGER reject_post_restore_graphql_receipt ON public.post_restore_receipts")
	require.NoError(t, err)
	reply = client.reply(t, query)
	require.Contains(t, string(reply.body), `"__typename":"PostRestored"`)
	require.Contains(t, string(reply.body), `"version":"2"`)
}
