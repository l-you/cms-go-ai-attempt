//go:build integration

package ory_test

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPostEditorNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	author := createPostFixtureAuthor(t, client, actor)

	var receipt struct {
		Data struct {
			Post struct {
				ID       string `json:"postId"`
				Shared   string `json:"globalRevisionId"`
				Revision string `json:"revisionId"`
			} `json:"createPost"`
		} `json:"data"`
	}

	created := client.reply(t, nativeCreatePostQuery(authorCreateClientID, author, "editor-read"))
	require.NoError(t, json.Unmarshal(created.body, &receipt))
	post := receipt.Data.Post
	require.NotEmpty(t, post.ID)

	operation := postEditorQuery(post.ID, "EN_US")
	expected := fmt.Sprintf(`{"data":{"adminPostDraft":{"locale":"EN_US","title":"Heading",
		"markdown":"Initial draft","slug":"editor-read","sharedDraftRevisionId":%q,
		"draftRevisionId":%q,"publishedRevisionId":null,"sharedPublishedRevisionId":null,
		"authorIds":[%q],"tagIds":[],"attachmentId":null}}}`,
		post.Shared, post.Revision, author)
	require.JSONEq(t, expected, string(client.reply(t, operation).body))
	require.JSONEq(t, `{"data":{"adminPostDraft":null}}`,
		string(client.reply(t, postEditorQuery(post.ID, "UK_UA")).body))

	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: fixtureAuthorOrigin, cookies: nil}
	denied := string(anonymous.reply(t, operation).body)
	require.Contains(t, denied, `"code":"UNAUTHENTICATED"`)
	require.NotContains(t, denied, "Initial draft")
	assertPublicPostGraphQL(t, fixture, anonymous, post.ID, post.Shared, post.Revision)
}

func postEditorQuery(postID, code string) string {
	return fmt.Sprintf(`{ adminPostDraft(selector: { postId: %q, locale: %s }) {
		locale title markdown slug sharedDraftRevisionId draftRevisionId
		publishedRevisionId sharedPublishedRevisionId authorIds tagIds attachmentId
	} }`, postID, code)
}

func assertPublicPostGraphQL(t *testing.T, fixture *oryFixture, client authorCreationHTTP, post, shared, local string) {
	t.Helper()

	const operation = `{ publicPostBySlug(slug: %q, locale: %s) {
		post { slug markdown kind } redirect { slug locale }
	} }`

	const (
		absent = `{"data":{"publicPostBySlug":null}}`
		slug   = "editor-read"
	)

	require.JSONEq(t, absent, string(client.reply(t, fmt.Sprintf(operation, slug, "EN_US")).body))

	var input sqlgen.PublishPostPointersParams

	require.NoError(t, input.PostID.Scan(post))
	require.NoError(t, input.ExpectedSharedRevisionID.Scan(shared))
	require.NoError(t, input.ExpectedLocaleRevisionID.Scan(local))

	input.Locale, input.PublishShared = string(locale.English), true
	_, err := sqlgen.New(fixture.database.admin).PublishPostPointers(t.Context(), input)
	require.NoError(t, err)

	expected := `{"data":{"publicPostBySlug":{"post":{"slug":"editor-read","markdown":"Initial draft",
		"kind":"SHORT"},"redirect":null}}}`
	require.JSONEq(t, expected, string(client.reply(t, fmt.Sprintf(operation, slug, "EN_US")).body))
	require.JSONEq(t, absent, string(client.reply(t, fmt.Sprintf(operation, slug, "UK_UA")).body))

	_, err = fixture.database.admin.Exec(t.Context(), `INSERT INTO public.post_slugs
		(locale, normalized_slug, post_id, redirect_slug) VALUES ($1, 'previous-route', $2, $3)`,
		input.Locale, input.PostID, slug)
	require.NoError(t, err)

	redirect := `{"data":{"publicPostBySlug":{"post":null,"redirect":{"slug":"editor-read","locale":"EN_US"}}}}`
	require.JSONEq(t, redirect, string(client.reply(t, fmt.Sprintf(operation, "previous-route", "EN_US")).body))
}
