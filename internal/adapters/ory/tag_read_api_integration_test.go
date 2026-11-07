//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPublicTagNativeGraphQLUsesExactIdentifierAndLocale(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	create := strings.Replace(
		nativeCreateTagQuery(authorCreateClientID, "Go_18", "Назва"), "locale:EN_US", "locale:UK_UA", 1)
	created := readNativeTagReceipt(t, bearer.reply(t, create))

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}

	found := public.reply(t, nativePublicTagQuery("Go_18", "UK_UA"))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"publicTagByIdentifier":{
        "id":%q,"identifier":"Go_18","locale":"UK_UA","title":"Назва"}}}`, created.TagID), string(found.body))
	assertPublicTagHidesMetadata(t, endpoint)
	assertNoPublicTag(t, public, "Go_18", "EN_US")
	assertNoPublicTag(t, public, "go_18", "UK_UA")
	assertNoPublicTag(t, public, "missing", "UK_UA")
	assertNoPublicTag(t, public, "with-hyphen", "UK_UA")

	assertPublicTagTitleUpdate(t, bearer, public, created)

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assertNoPublicTag(t, public, "Go_18", "UK_UA")
	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = true WHERE code = 'uk-UA'")
	require.NoError(t, err)

	target := nativeTagTarget(created.TagID, created.GlobalRevisionID, "1", "")
	retire := nativeTagMutation("retireTag", fmt.Sprintf(`{commandId:%q,target:%s}`, authorCreateOtherClientID, target))
	retired := readNativeTagWrite(t, bearer.reply(t, retire))
	require.True(t, retired.Retired)
	assertNoPublicTag(t, public, "Go_18", "UK_UA")
}

func nativePublicTagQuery(name, code string) string {
	return fmt.Sprintf(`{ publicTagByIdentifier(identifier:%q,locale:%s) { id identifier locale title } }`, name, code)
}

func assertNoPublicTag(t *testing.T, public authorCreationHTTP, name, code string) {
	t.Helper()

	assert.JSONEq(t, `{"data":{"publicTagByIdentifier":null}}`,
		string(public.reply(t, nativePublicTagQuery(name, code)).body))
}

func assertPublicTagHidesMetadata(t *testing.T, endpoint string) {
	t.Helper()

	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: `{publicTagByIdentifier(identifier:"Go_18",locale:UK_UA){retired head{revisionId}}}`})
	require.NoError(t, err)
	reply := apiGraphQLReply(t, endpoint, "", string(body))
	require.Equal(t, http.StatusBadRequest, reply.status)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
}

func assertPublicTagTitleUpdate(
	t *testing.T, bearer, public authorCreationHTTP, created nativeTagReceipt,
) {
	t.Helper()

	target := nativeTagTarget(created.TagID, created.LocaleRevisionID, "1", "UK_UA")
	edit := nativeTagMutation("editTagTitle", fmt.Sprintf(
		`{commandId:%q,target:%s,title:"Оновлено"}`, translationEditCommandID, target))
	saved := readNativeTagWrite(t, bearer.reply(t, edit))
	require.Equal(t, "2", saved.Head.Version)
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"publicTagByIdentifier":{
        "id":%q,"identifier":"Go_18","locale":"UK_UA","title":"Оновлено"}}}`, created.TagID),
		string(public.reply(t, nativePublicTagQuery("Go_18", "UK_UA")).body))
}
