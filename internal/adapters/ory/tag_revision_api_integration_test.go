//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminTagRevisionNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	created := readNativeTagReceipt(t, request.reply(t,
		nativeCreateTagQuery(authorCreateClientID, "Versioned", "Original")))
	shared := fmt.Sprintf("{id:%q}", created.TagID)
	localized := fmt.Sprintf("{id:%q,locale:EN_US}", created.TagID)
	reply := request.reply(t, nativeTagRevisionQuery(shared, created.GlobalRevisionID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminTagRevision":{
        "summary":{"head":{"revisionId":%q,"version":"1"},"action":"CREATE"},"restoredFrom":null,
        "shared":{"identifier":"Versioned","retired":false},"translation":null}}}`,
		created.GlobalRevisionID), string(reply.body))

	restored := nativeTagHistoryTitleRestore(t, request, created)
	local := request.reply(t, nativeTagRevisionQuery(localized, restored.Head.RevisionID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminTagRevision":{
        "summary":{"head":{"revisionId":%q,"version":"3"},"action":"RESTORE"},
        "restoredFrom":{"revisionId":%q,"version":"1"},"shared":null,
        "translation":{"locale":"EN_US","title":"Original"}}}}`,
		restored.Head.RevisionID, created.LocaleRevisionID), string(local.body))

	history := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(localized, "")))
	require.Len(t, history.Entries, 3)
	edited := request.reply(t, nativeTagRevisionQuery(localized, history.Entries[1].Head.RevisionID))
	assert.Contains(t, string(edited.body), `"title":"Changed"`)
	assert.Contains(t, string(edited.body), `"restoredFrom":null`)
	assertNativeTagRevisionScope(t, request, created, actor)
	assertNativeTagRevisionMalformed(t, request, created)

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t,
		nativeTagRevisionQuery(localized, restored.Head.RevisionID)).body), `"code":"UNAUTHENTICATED"`)
}

func nativeTagRevisionQuery(scope, revision string) string {
	return fmt.Sprintf(`{adminTagRevision(selector:{scope:%s,revisionId:%q}){
        summary{head{revisionId version}action}restoredFrom{revisionId version}
        shared{identifier retired}translation{locale title}
    }}`, scope, revision)
}

func assertNativeTagRevisionScope(
	t *testing.T, request authorCreationHTTP, created nativeTagReceipt, foreignID string,
) {
	t.Helper()

	for _, scope := range []string{
		fmt.Sprintf("{id:%q}", created.TagID),
		fmt.Sprintf("{id:%q,locale:UK_UA}", created.TagID),
		fmt.Sprintf("{id:%q,locale:EN_US}", foreignID),
	} {
		reply := request.reply(t, nativeTagRevisionQuery(scope, created.LocaleRevisionID))
		assert.JSONEq(t, `{"data":{"adminTagRevision":null}}`, string(reply.body))
	}

	localized := fmt.Sprintf("{id:%q,locale:EN_US}", created.TagID)
	for _, revision := range []string{created.GlobalRevisionID, foreignID, authorCreateClientID} {
		reply := request.reply(t, nativeTagRevisionQuery(localized, revision))
		assert.JSONEq(t, `{"data":{"adminTagRevision":null}}`, string(reply.body))
	}
}

func assertNativeTagRevisionMalformed(t *testing.T, request authorCreationHTTP, created nativeTagReceipt) {
	t.Helper()

	for _, query := range []string{
		nativeTagRevisionQuery(`{id:"invalid-tag-scope"}`, created.GlobalRevisionID),
		nativeTagRevisionQuery(fmt.Sprintf("{id:%q}", created.TagID), "invalid-tag-revision"),
	} {
		assert.Contains(t, string(request.reply(t, query).body), `"code":"BAD_REQUEST"`)
	}
}
