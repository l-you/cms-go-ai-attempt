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

func TestAdminTagNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	editorRequest := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	create := strings.Replace(
		nativeCreateTagQuery(authorCreateClientID, "AdminTag", "Назва"), "locale:EN_US", "locale:UK_UA", 1)
	created := readNativeTagReceipt(t, editorRequest.reply(t, create))
	query := nativeAdminTagQuery(created.TagID, "UK_UA")
	reply := editorRequest.reply(t, query)
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminTag":{
        "id":%q,"identifier":"AdminTag","retired":false,"head":{"revisionId":%q,"version":"1"},
        "translation":{"locale":"UK_UA","title":"Назва","head":{"revisionId":%q,"version":"1"}}}}}`,
		created.TagID, created.GlobalRevisionID, created.LocaleRevisionID), string(reply.body))
	assert.Contains(t, string(editorRequest.reply(t, nativeAdminTagQuery(created.TagID, "EN_US")).body),
		`"translation":null`)
	assert.JSONEq(t, `{"data":{"adminTag":null}}`,
		string(editorRequest.reply(t, nativeAdminTagQuery(actor, "UK_UA")).body))

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, query).body), `"code":"UNAUTHENTICATED"`)

	malformed := editorRequest.reply(t, nativeAdminTagQuery("invalid-tag-id", "UK_UA"))
	assert.Contains(t, string(malformed.body), `"code":"BAD_REQUEST"`)
	assert.NotContains(t, string(malformed.body), "invalid-tag-id")

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET user_role = 1 WHERE id = $1", actor)
	require.NoError(t, err)
	assert.JSONEq(t, string(reply.body), string(editorRequest.reply(t, query).body))
	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assert.JSONEq(t, string(reply.body), string(editorRequest.reply(t, query).body))

	target := nativeTagTarget(created.TagID, created.GlobalRevisionID, "1", "")
	retire := nativeTagMutation("retireTag", fmt.Sprintf(`{commandId:%q,target:%s}`, authorCreateOtherClientID, target))
	require.True(t, readNativeTagWrite(t, editorRequest.reply(t, retire)).Retired)
	retired := editorRequest.reply(t, query)
	assert.Contains(t, string(retired.body), `"retired":true`)
	assert.Contains(t, string(retired.body), `"version":"2"`)

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET active = false WHERE id = $1", actor)
	require.NoError(t, err)
	assert.Contains(t, string(editorRequest.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
}

func nativeAdminTagQuery(tagID, code string) string {
	return fmt.Sprintf(`{ adminTag(selector:{id:%q,locale:%s}) {
        id identifier retired head { revisionId version }
        translation { locale title head { revisionId version } }
    }}`, tagID, code)
}
