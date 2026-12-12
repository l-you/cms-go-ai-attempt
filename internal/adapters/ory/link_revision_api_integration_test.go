//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertNativeExternalLinkSnapshots(
	t *testing.T, bearer authorCreationHTTP, receipt nativeExternalLinkReceipt, retiredRevision string,
) {
	t.Helper()

	shared := fmt.Sprintf("{id:%q}", receipt.ExternalLinkID)
	localized := fmt.Sprintf("{id:%q,locale:UK_UA}", receipt.ExternalLinkID)
	initial := bearer.reply(t, nativeExternalLinkRevisionQuery(shared, receipt.GlobalRevisionID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminExternalLinkRevision":{"summary":{"head":{"revisionId":%q,
        "version":"1"},"action":"CREATE"},"restoredFrom":null,"shared":{"targetUrl":%q,"retired":false},
        "translation":null}}}`, receipt.GlobalRevisionID, nativeLinkURI), string(initial.body))

	retired := bearer.reply(t, nativeExternalLinkRevisionQuery(shared, retiredRevision))
	assert.Contains(t, string(retired.body), `"retired":true`)
	local := bearer.reply(t, nativeExternalLinkRevisionQuery(localized, receipt.LocaleRevisionID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminExternalLinkRevision":{"summary":{"head":{"revisionId":%q,
        "version":"1"},"action":"CREATE"},"restoredFrom":null,"shared":null,
        "translation":{"locale":"UK_UA","title":%q}}}}`, receipt.LocaleRevisionID, nativeLinkTitle), string(local.body))

	english := fmt.Sprintf("{id:%q,locale:EN_US}", receipt.ExternalLinkID)
	for _, scope := range []string{shared, english, fmt.Sprintf("{id:%q,locale:UK_UA}", retiredRevision)} {
		reply := bearer.reply(t, nativeExternalLinkRevisionQuery(scope, receipt.LocaleRevisionID))
		assert.JSONEq(t, `{"data":{"adminExternalLinkRevision":null}}`, string(reply.body))
	}

	anonymous := bearer
	anonymous.token = ""
	reply := anonymous.reply(t, nativeExternalLinkRevisionQuery(shared, retiredRevision))
	assert.Contains(t, string(reply.body), `"code":"UNAUTHENTICATED"`)
}

func nativeExternalLinkRevisionQuery(scope, revision string) string {
	return fmt.Sprintf(`{adminExternalLinkRevision(selector:{scope:%s,revisionId:%q}){
        summary{head{revisionId version}action} restoredFrom{revisionId version}
        shared{targetUrl retired} translation{locale title}}}`, scope, revision)
}
