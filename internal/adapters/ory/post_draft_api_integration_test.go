//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestPostDraftNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	post, revision := seedNativePostDraft(t, fixture, actor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	client := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}

	operation := nativePostDraftQuery(authorCreateClientID, post, revision, "Draft body")
	saved := client.reply(t, operation)
	require.Contains(t, string(saved.body), `"__typename":"PostDraftSaved"`)
	assert.Contains(t, string(saved.body), `"version":"2"`)
	assert.JSONEq(t, string(saved.body), string(client.reply(t, operation).body))

	changed := client.reply(t, nativePostDraftQuery(authorCreateClientID, post, revision, "Changed body"))
	assert.Contains(t, string(changed.body), `"__typename":"CommandConflict"`)

	stale := client.reply(t, nativePostDraftQuery(authorCreateOtherClientID, post, revision, "Draft body"))
	assert.Contains(t, string(stale.body), `"code":"STALE_REVISION"`)

	invalid := client.reply(t, nativePostDraftQuery(authorCreateOtherClientID, post, revision, "[bad](micro_post://bad)"))
	assert.Contains(t, string(invalid.body), `"code":"INVALID_MARKDOWN_REFERENCE"`)
	assert.Contains(t, string(invalid.body), `"linkIndex":0`)

	anonymous := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	denied := anonymous.reply(t, operation)
	assert.Contains(t, string(denied.body), "ORIGIN_FORBIDDEN")

	anonymous.origin = fixtureAuthorOrigin
	denied = anonymous.reply(t, operation)
	assert.Contains(t, string(denied.body), "UNAUTHENTICATED")
}

func nativePostDraftQuery(command, post, revision, markdown string) string {
	return fmt.Sprintf(`mutation {
		savePostTranslationDraft(input: {
			commandId: %q, postId: %q, expectedRevisionId: %q, locale: EN_US,
			title: "Heading", markdown: %q, slug: "draft", saveKind: MANUAL
		}) {
			__typename
			... on PostDraftSaved { postId revisionId version }
			... on PostDraftRejected { code linkIndex }
		}
	}`, command, post, revision, markdown)
}

func seedNativePostDraft(t *testing.T, fixture *oryFixture, actor string) (string, string) {
	t.Helper()

	var post, revision string

	err := fixture.database.admin.QueryRow(t.Context(), `WITH post AS (
		INSERT INTO public.posts (id) VALUES (uuidv7()) RETURNING id
	), change AS (
		INSERT INTO public.post_changes (id, post_id, actor_id, command_id, origin, save_kind)
		SELECT uuidv7(), id, $1, gen_random_uuid(), 1, 2 FROM post RETURNING id, post_id
	), snapshot AS (
		INSERT INTO public.post_translation_revisions (id, post_id, locale, change_id, sequence, title, content, slug)
		SELECT uuidv7(), post_id, 'en-US', id, 1, 'Heading', 'Initial draft', 'initial-draft' FROM change
		RETURNING id, post_id
	)
	INSERT INTO public.post_translations (post_id, locale, draft_sequence, draft_revision_id)
	SELECT post_id, 'en-US', 1, id FROM snapshot RETURNING post_id::text, draft_revision_id::text`, actor).
		Scan(&post, &revision)
	require.NoError(t, err)

	return post, revision
}
