//go:build integration

package ory_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminAuthorNativeGraphQL(t *testing.T) {
	const authorLocale = "UK_UA"

	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	editorRequest := authorCreationHTTP{endpoint: endpoint, token: authenticated.token, origin: "", cookies: nil}
	create := nativeAuthorCreateQuery(actor, authorCreateClientID, "Ada Editor", "Ada")
	create = strings.Replace(create, "locale:EN_US", "locale:"+authorLocale, 1)
	receipt := readNativeAuthorReceipt(t, editorRequest.reply(t, create))

	query := nativeAdminAuthorQuery(receipt.AuthorID, authorLocale)
	reply := editorRequest.reply(t, query)
	require.Equal(t, http.StatusOK, reply.status)
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminAuthor":{"id":%q,"slug":"ada-editor","userId":%q,"avatar":null,
        "retired":false,"head":{"revisionId":%q,"version":"1"},
        "translation":{"locale":"UK_UA","name":"Ada","bio":null,"head":{"revisionId":%q,"version":"1"}}}}}`,
		receipt.AuthorID, actor, receipt.GlobalRevisionID, receipt.LocaleRevisionID), string(reply.body))

	missing := editorRequest.reply(t, nativeAdminAuthorQuery(receipt.AuthorID, "EN_US"))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminAuthor":{"id":%q,"slug":"ada-editor","userId":%q,"avatar":null,
        "retired":false,"head":{"revisionId":%q,"version":"1"},"translation":null}}}`,
		receipt.AuthorID, actor, receipt.GlobalRevisionID), string(missing.body))

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, query).body), `"code":"UNAUTHENTICATED"`)

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.cms_users SET user_role = 1 WHERE id = $1", actor)
	require.NoError(t, err)
	assert.JSONEq(t, string(reply.body), string(editorRequest.reply(t, query).body))

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assert.JSONEq(t, string(reply.body), string(editorRequest.reply(t, query).body))

	retireNativePublicAuthor(t, fixture, actor, receipt.AuthorID)
	retired := editorRequest.reply(t, query)
	assert.Contains(t, string(retired.body), `"retired":true`)
	assert.Contains(t, string(retired.body), `"version":"2"`)
}

func nativeAdminAuthorQuery(authorID, code string) string {
	return fmt.Sprintf(`{adminAuthor(selector:{id:%q,locale:%s}){
        id slug userId avatar{id} retired head{revisionId version}
        translation{locale name bio head{revisionId version}}
    }}`, authorID, code)
}
