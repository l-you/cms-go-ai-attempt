//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestTagWriteLifecycleNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	created := readNativeTagReceipt(t, bearer.reply(t, nativeCreateTagQuery(authorCreateClientID, "Lifecycle", "Initial")))
	target := nativeTagTarget(created.TagID, created.LocaleRevisionID, "1", "EN_US")
	edit := nativeTagMutation("editTagTitle", fmt.Sprintf(
		`{commandId:%q,target:%s,title:"Edited"}`, translationEditCommandID, target))
	edited := readNativeTagWrite(t, bearer.reply(t, edit))
	require.NotNil(t, edited.Locale)
	assert.Equal(t, "EN_US", *edited.Locale)
	assert.Equal(t, "2", edited.Head.Version)
	target = nativeTagTarget(created.TagID, edited.Head.RevisionID, edited.Head.Version, "EN_US")
	restore := nativeTagMutation("restoreTagTranslation", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, translationRestoreCommandID, target, created.LocaleRevisionID))
	restored := readNativeTagWrite(t, bearer.reply(t, restore))
	assert.Equal(t, "3", restored.Head.Version)

	add := nativeTagMutation("addTagLocale", fmt.Sprintf(
		`{commandId:%q,tagId:%q,locale:UK_UA,title:"Назва"}`, authorCreateOtherClientID, created.TagID))
	addReply := bearer.reply(t, add)
	added := readNativeTagWrite(t, addReply)
	require.NotNil(t, added.Locale)
	assert.Equal(t, "UK_UA", *added.Locale)
	assert.Equal(t, "1", added.Head.Version)
	assert.JSONEq(t, string(addReply.body), string(bearer.reply(t, add).body))

	retired := nativeRetireAndRestoreTag(t, bearer, created)
	assert.Equal(t, "3", retired.Head.Version)
	assert.Equal(t, edited, readNativeTagWrite(t, bearer.reply(t, edit)))

	var documents, exact int

	require.NoError(t, fixture.database.admin.QueryRow(t.Context(), `SELECT count(*), count(*) FILTER (
        WHERE tag_global_revision_id = $2 AND
            ((locale = 'en-US' AND display_title = 'Initial' AND tag_locale_revision_id = $3)
                OR (locale = 'uk-UA' AND display_title = 'Назва' AND tag_locale_revision_id = $4)))
        FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1`,
		created.TagID, retired.Head.RevisionID, restored.Head.RevisionID, added.Head.RevisionID).Scan(&documents, &exact))
	assert.Equal(t, 2, documents)
	assert.Equal(t, 2, exact)
}

func nativeRetireAndRestoreTag(
	t *testing.T, bearer authorCreationHTTP, created nativeTagReceipt,
) nativeTagWriteReceipt {
	t.Helper()

	target := nativeTagTarget(created.TagID, created.GlobalRevisionID, "1", "")
	retire := nativeTagMutation("retireTag", fmt.Sprintf(`{commandId:%q,target:%s}`, authorCreateClientID, target))
	retired := readNativeTagWrite(t, bearer.reply(t, retire))
	assert.True(t, retired.Retired)
	assert.Nil(t, retired.Locale)
	target = nativeTagTarget(created.TagID, retired.Head.RevisionID, retired.Head.Version, "")
	refused := nativeTagMutation("editTagIdentifier", fmt.Sprintf(
		`{commandId:%q,target:%s,identifier:"Refused"}`, tagNoopCommandID, target))
	assert.Contains(t, string(bearer.reply(t, refused).body), `"code":"TAG_RETIRED"`)

	restore := nativeTagMutation("restoreTagShared", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, translationEditCommandID, target, created.GlobalRevisionID))
	assert.Contains(t, string(bearer.reply(t, restore).body), `"conflictCode":"COMMAND_CONFLICT"`)
	restore = nativeTagMutation("restoreTagShared", fmt.Sprintf(
		`{commandId:%q,target:%s,sourceRevisionId:%q}`, tagSharedRestoreCommandID, target, created.GlobalRevisionID))
	reactivated := readNativeTagWrite(t, bearer.reply(t, restore))
	assert.False(t, reactivated.Retired)

	return reactivated
}
