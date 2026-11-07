//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func assertNativeTagWriteValidation(
	t *testing.T, bearer authorCreationHTTP, created nativeTagReceipt, edited nativeTagWriteReceipt,
) {
	t.Helper()

	changed := nativeEditTagIdentifier(created, authorCreateOtherClientID, "Different")
	assert.Contains(t, string(bearer.reply(t, changed).body), `"conflictCode":"COMMAND_CONFLICT"`)

	stale := nativeEditTagIdentifier(created, translationEditCommandID, "Stale")
	assert.Contains(t, string(bearer.reply(t, stale).body), `"__typename":"TagWriteStale"`)

	target := nativeTagTarget(created.TagID, edited.Head.RevisionID, edited.Head.Version, "")
	unchanged := nativeTagMutation("editTagIdentifier", fmt.Sprintf(
		`{commandId:%q,target:%s,identifier:"After"}`, tagNoopCommandID, target))
	assert.Equal(t, edited, readNativeTagWrite(t, bearer.reply(t, unchanged)))

	invalidTarget := nativeTagTarget(created.TagID, edited.Head.RevisionID, "02", "")
	invalid := nativeTagMutation("editTagIdentifier", fmt.Sprintf(
		`{commandId:%q,target:%s,identifier:"Invalid"}`, translationRestoreCommandID, invalidTarget))
	assert.Contains(t, string(bearer.reply(t, invalid).body), `"field":"EXPECTED_VERSION"`)
	invalid = nativeTagMutation("editTagIdentifier", fmt.Sprintf(
		`{commandId:%q,target:%s,identifier:"with-hyphen"}`, translationRestoreCommandID, target))
	assert.Contains(t, string(bearer.reply(t, invalid).body), `"field":"IDENTIFIER"`)

	localized := nativeTagTarget(created.TagID, created.LocaleRevisionID, "1", "EN_US")
	invalid = nativeTagMutation("editTagTitle", fmt.Sprintf(
		`{commandId:%q,target:%s,title:"  "}`, translationRestoreCommandID, localized))
	assert.Contains(t, string(bearer.reply(t, invalid).body), `"field":"TITLE"`)

	wrongScope := nativeTagMutation("restoreTagTranslation", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, translationRestoreCommandID, localized, created.GlobalRevisionID))
	assert.Contains(t, string(bearer.reply(t, wrongScope).body), `"code":"SOURCE_NOT_FOUND"`)

	malformedTarget := nativeTagTarget("invalid-target-uuid", created.GlobalRevisionID, "1", "")
	malformed := nativeTagMutation("retireTag", fmt.Sprintf(
		`{commandId:%q,target:%s}`, translationRestoreCommandID, malformedTarget))
	reply := bearer.reply(t, malformed)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(reply.body), "invalid-target-uuid")
}
