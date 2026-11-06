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

func TestPublicAuthorNativeGraphQLUsesExactLocale(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	avatar := seedPublicAuthorAvatar(t, fixture, actor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)

	editorRequest := authorCreationHTTP{endpoint: endpoint, token: authenticated.token, origin: "", cookies: nil}
	create := nativeAuthorCreateQuery(actor, authorCreateClientID, "Ada Example", "Ада")
	create = strings.Replace(create, "locale:EN_US", fmt.Sprintf("avatarId:%q, locale:UK_UA", avatar), 1)
	receipt := readNativeAuthorReceipt(t, editorRequest.reply(t, create))

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	found := public.reply(t, nativePublicAuthorQuery("Ada Example", "UK_UA"))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"publicAuthorBySlug":{
        "id":%q,"slug":"ada-example","locale":"UK_UA","name":"Ада","bio":null,"avatar":{"id":%q}}}}`,
		receipt.AuthorID, avatar),
		string(found.body))
	assertPublicAuthorDoesNotExposeUser(t, endpoint)

	assertNoPublicAuthor(t, public, "ada-example", "EN_US")
	assertNoPublicAuthor(t, public, "missing-author", "UK_UA")
	assertNoPublicAuthor(t, public, "!", "UK_UA")

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assertNoPublicAuthor(t, public, "ada-example", "UK_UA")

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = true WHERE code = 'uk-UA'")
	require.NoError(t, err)
	retireNativePublicAuthor(t, fixture, actor, receipt.AuthorID)
	assertNoPublicAuthor(t, public, "ada-example", "UK_UA")
}

func nativePublicAuthorQuery(slug, code string) string {
	return fmt.Sprintf(`{ publicAuthorBySlug(slug: %q, locale: %s) { id slug locale name bio avatar { id } } }`,
		slug, code)
}

func assertNoPublicAuthor(t *testing.T, request authorCreationHTTP, slug, code string) {
	t.Helper()

	reply := request.reply(t, nativePublicAuthorQuery(slug, code))
	assert.JSONEq(t, `{"data":{"publicAuthorBySlug":null}}`, string(reply.body))
}

func retireNativePublicAuthor(t *testing.T, fixture *oryFixture, actor, authorID string) {
	t.Helper()

	_, err := fixture.database.admin.Exec(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 1, 4, 1, gen_random_uuid()) RETURNING id
    ), head AS (
        UPDATE public.authors SET deleted_at = statement_timestamp(), updated_at = statement_timestamp(),
            row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE id = $2 RETURNING id, slug, user_id, avatar_id, row_version, current_revision_id, deleted_at
    )
    INSERT INTO public.author_revisions (id, author_id, row_version, change_id, slug, user_id, avatar_id, deleted_at)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.slug, head.user_id, head.avatar_id,
        head.deleted_at FROM head CROSS JOIN change`, actor, authorID)
	require.NoError(t, err)
}

func seedPublicAuthorAvatar(t *testing.T, fixture *oryFixture, actor string) string {
	t.Helper()

	var avatar string

	err := fixture.database.admin.QueryRow(t.Context(), `WITH blob AS (
        INSERT INTO public.media_blobs (id, sha256_digest, byte_length, mime_type, width, height)
        VALUES (uuidv7(), sha256('author fixture'::bytea), 512, 'image/png', 32, 64) RETURNING id
    )
    INSERT INTO public.media (id, blob_id, original_filename, created_by)
    SELECT uuidv7(), id, 'fixture.png', $1 FROM blob RETURNING id::text`, actor).Scan(&avatar)
	require.NoError(t, err)

	return avatar
}

func assertPublicAuthorDoesNotExposeUser(t *testing.T, endpoint string) {
	t.Helper()

	body, err := json.Marshal(struct {
		Query string `json:"query"`
	}{Query: `{ publicAuthorBySlug(slug: "ada-example", locale: UK_UA) { userId } }`})
	require.NoError(t, err)

	reply := apiGraphQLReply(t, endpoint, "", string(body))
	require.Equal(t, http.StatusBadRequest, reply.status)
	assert.Contains(t, string(reply.body), `"code":"BAD_REQUEST"`)
}
