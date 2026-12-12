//go:build integration && s3integration

package ory_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const deleteMediaFixtureCommand = "019bed23-1c20-7000-8000-000000000031"

func assertNativeMediaDeletion(
	t *testing.T, fixture *oryFixture, anonymous, editor authorCreationHTTP, mediaID, scope string,
) {
	t.Helper()

	protectedID := retainNativeMediaAttachment(t, fixture, mediaID)
	mutation := fmt.Sprintf(`mutation {deleteMedia(input:{commandId:%q,mediaId:%q}) {
		kind:__typename ... on MediaDeleted {mediaId deletedAt}
		... on MediaDeleteRejected {code}
	}}`, deleteMediaFixtureCommand, mediaID)
	require.Contains(t, string(anonymous.reply(t, mutation).body), `"code":"UNAUTHENTICATED"`)

	protected := strings.Replace(mutation, mediaID, protectedID, 1)
	require.Contains(t, string(editor.reply(t, protected).body), `"code":"MEDIA_REFERENCED"`)

	accepted := editor.reply(t, mutation)
	require.Contains(t, string(accepted.body), `"kind":"MediaDeleted"`)
	require.Contains(t, string(accepted.body), fmt.Sprintf(`"mediaId":%q`, mediaID))
	require.JSONEq(t, string(accepted.body), string(editor.reply(t, mutation).body))
	require.Contains(t, string(editor.reply(t, protected).body), `"kind":"CommandConflict"`)

	public := fmt.Sprintf(`{publicMedia(input:%s){id}}`, scope)
	require.Contains(t, string(anonymous.reply(t, public).body), `"publicMedia":null`)

	history := fmt.Sprintf(`{adminMediaHistory(scope:%s,first:1){entries{head{version}}}}`, scope)
	require.Contains(t, string(editor.reply(t, history).body), `"version":"3"`)
}

func retainNativeMediaAttachment(t *testing.T, fixture *oryFixture, existing string) string {
	t.Helper()

	var medium string

	err := fixture.database.admin.QueryRow(t.Context(), `INSERT INTO public.media (id,blob_id,original_filename,created_by)
		SELECT uuidv7(),blob_id,'protected.png',created_by FROM public.media WHERE id=$1
		RETURNING id::text`, existing).Scan(&medium)
	require.NoError(t, err)
	_, err = fixture.database.admin.Exec(t.Context(), `WITH post AS (
		INSERT INTO public.posts (id) VALUES (uuidv7()) RETURNING id
	), change AS (
		INSERT INTO public.post_changes (id,post_id,actor_id,command_id,origin,save_kind)
		SELECT uuidv7(),post.id,media.created_by,uuidv7(),1,2 FROM post
		CROSS JOIN public.media WHERE media.id=$1 RETURNING id,post_id
	)
	INSERT INTO public.post_global_revisions (id,post_id,change_id,sequence,attachment_id,author_count,tag_count)
	SELECT uuidv7(),post_id,id,1,$1,0,0 FROM change`, medium)
	require.NoError(t, err)

	return medium
}
