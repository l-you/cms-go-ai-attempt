//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminTagHistoryRetainsScopedRestoreAndRetirement(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	created := readNativeTagReceipt(t, request.reply(t,
		nativeCreateTagQuery(authorCreateClientID, "Lifecycle", "Initial")))
	restored := nativeTagHistoryTitleRestore(t, request, created)
	target := nativeTagTarget(created.TagID, created.GlobalRevisionID, "1", "")
	retire := nativeTagMutation("retireTag", fmt.Sprintf(`{commandId:%q,target:%s}`, authorCreateClientID, target))
	retired := readNativeTagWrite(t, request.reply(t, retire))
	require.True(t, retired.Retired)

	shared := fmt.Sprintf("{id:%q}", created.TagID)
	localized := fmt.Sprintf("{id:%q,locale:EN_US}", created.TagID)
	global := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(shared, "")))
	assertTagHistoryActions(t, global, "DELETE", "CREATE")
	local := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(localized, "")))
	assertTagHistoryActions(t, local, "RESTORE", "UPDATE", "CREATE")
	assert.Equal(t, restored.Head.RevisionID, local.Entries[0].Head.RevisionID)

	target = nativeTagTarget(created.TagID, retired.Head.RevisionID, retired.Head.Version, "")
	restore := nativeTagMutation("restoreTagShared", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, tagSharedRestoreCommandID, target, created.GlobalRevisionID))
	require.False(t, readNativeTagWrite(t, request.reply(t, restore)).Retired)
	global = readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(shared, "")))
	assertTagHistoryActions(t, global, "RESTORE", "DELETE", "CREATE")

	add := nativeTagMutation("addTagLocale", fmt.Sprintf(
		`{commandId:%q,tagId:%q,locale:UK_UA,title:"Назва"}`, authorCreateOtherClientID, created.TagID))
	added := readNativeTagWrite(t, request.reply(t, add))
	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)

	ukrainian := fmt.Sprintf("{id:%q,locale:UK_UA}", created.TagID)
	disabled := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(ukrainian, "")))
	assertTagHistoryActions(t, disabled, "UPDATE")
	assert.Equal(t, added.Head.RevisionID, disabled.Entries[0].Head.RevisionID)

	absent := fmt.Sprintf("{id:%q,locale:JA_JP}", created.TagID)
	empty := readNativeTagHistory(t, request.reply(t, nativeTagHistoryQuery(absent, "")))
	assert.Empty(t, empty.Entries)
	assert.Nil(t, empty.EndCursor)
	assert.False(t, empty.HasNextPage)
}

func nativeTagHistoryTitleRestore(
	t *testing.T, request authorCreationHTTP, created nativeTagReceipt,
) nativeTagWriteReceipt {
	t.Helper()

	target := nativeTagTarget(created.TagID, created.LocaleRevisionID, "1", "EN_US")
	edit := nativeTagMutation("editTagTitle", fmt.Sprintf(
		`{commandId:%q,target:%s,title:"Changed"}`, translationEditCommandID, target))
	edited := readNativeTagWrite(t, request.reply(t, edit))
	target = nativeTagTarget(created.TagID, edited.Head.RevisionID, edited.Head.Version, "EN_US")
	restore := nativeTagMutation("restoreTagTranslation", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, translationRestoreCommandID, target, created.LocaleRevisionID))

	return readNativeTagWrite(t, request.reply(t, restore))
}

func assertTagHistoryActions(t *testing.T, page nativeTagHistoryPage, actions ...string) {
	t.Helper()

	require.Len(t, page.Entries, len(actions))

	for index, expected := range actions {
		assert.Equal(t, expected, page.Entries[index].Action)
		assert.NotEmpty(t, page.Entries[index].CreatedAt)
	}
}
