//go:build integration

package ory_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminTagRevisionRetainsSharedSnapshots(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	create := strings.Replace(nativeCreateTagQuery(authorCreateClientID, "Before", "Original"),
		"locale:EN_US", "locale:UK_UA", 1)
	created := readNativeTagReceipt(t, request.reply(t, create))
	shared := fmt.Sprintf("{id:%q}", created.TagID)
	edited := readNativeTagWrite(t, request.reply(t,
		nativeEditTagIdentifier(created, authorCreateOtherClientID, "Renamed")))
	target := nativeTagTarget(created.TagID, edited.Head.RevisionID, edited.Head.Version, "")
	retire := nativeTagMutation("retireTag", fmt.Sprintf(`{commandId:%q,target:%s}`, authorCreateClientID, target))
	retired := readNativeTagWrite(t, request.reply(t, retire))
	assertNativeTagSharedSnapshot(t, request, shared, retired.Head.RevisionID, "3", "DELETE", "Renamed", true)

	target = nativeTagTarget(created.TagID, retired.Head.RevisionID, retired.Head.Version, "")
	restore := nativeTagMutation("restoreTagShared", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, tagSharedRestoreCommandID, target, created.GlobalRevisionID))
	restored := readNativeTagWrite(t, request.reply(t, restore))
	reply := request.reply(t, nativeTagRevisionQuery(shared, restored.Head.RevisionID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminTagRevision":{
        "summary":{"head":{"revisionId":%q,"version":"4"},"action":"RESTORE"},
        "restoredFrom":{"revisionId":%q,"version":"1"},
        "shared":{"identifier":"Before","retired":false},"translation":null}}}`,
		restored.Head.RevisionID, created.GlobalRevisionID), string(reply.body))
	assertNativeTagSharedSnapshot(t, request, shared, created.GlobalRevisionID, "1", "CREATE", "Before", false)
	assertNativeTagSharedSnapshot(t, request, shared, edited.Head.RevisionID, "2", "UPDATE", "Renamed", false)
	assertNativeTagSharedSnapshot(t, request, shared, retired.Head.RevisionID, "3", "DELETE", "Renamed", true)
	assertNativeTagRevisionRetainedLocale(t, fixture, request, created, actor)
}

func assertNativeTagSharedSnapshot(
	t *testing.T, request authorCreationHTTP, scope, revision, version, action, name string, retired bool,
) {
	t.Helper()

	reply := request.reply(t, nativeTagRevisionQuery(scope, revision))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminTagRevision":{
        "summary":{"head":{"revisionId":%q,"version":%q},"action":%q},"restoredFrom":null,
        "shared":{"identifier":%q,"retired":%t},"translation":null}}}`,
		revision, version, action, name, retired), string(reply.body))
}

func assertNativeTagRevisionRetainedLocale(
	t *testing.T, fixture *oryFixture, request authorCreationHTTP, created nativeTagReceipt, actor string,
) {
	t.Helper()

	localized := fmt.Sprintf("{id:%q,locale:UK_UA}", created.TagID)
	query := nativeTagRevisionQuery(localized, created.LocaleRevisionID)
	before := request.reply(t, query)
	assert.Contains(t, string(before.body), `"title":"Original"`)

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assert.JSONEq(t, string(before.body), string(request.reply(t, query).body))

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET user_role = 1 WHERE id = $1", actor)
	require.NoError(t, err)
	assert.JSONEq(t, string(before.body), string(request.reply(t, query).body))

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET active = false WHERE id = $1", actor)
	require.NoError(t, err)
	assert.Contains(t, string(request.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
}
