//go:build integration && (s3integration || adminbrowser)

package ory_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
)

const fixturePublicAlt = "Ein Kater"

func assertNativePublicMedia(t *testing.T, fixture *oryFixture, anonymous, editor authorCreationHTTP, actor string) {
	t.Helper()

	mediaID := seedPublicMedia(t, fixture, actor)
	query := fmt.Sprintf(`query { publicMedia(input:{id:%q,locale:DE_DE}) {
	    id locale alt description caption contentType width height byteLength
	}}`, mediaID)
	found := anonymous.reply(t, query)
	require.Contains(t, string(found.body), `"alt":"Ein Kater"`)
	require.Contains(t, string(found.body), `"description":null`)
	require.Contains(t, string(found.body), `"caption":""`)
	require.Contains(t, string(found.body), `"contentType":"image/png"`)
	require.Contains(t, string(found.body), `"width":12`)
	require.Contains(t, string(found.body), `"height":8`)
	changePublicMediaText(t, fixture.database.admin, mediaID, actor)
	require.Contains(t, string(anonymous.reply(t, query).body), `"alt":"Ein neuer Text"`)
	assertEditorialMediaHistory(t, anonymous, editor, mediaID)

	missing := fmt.Sprintf(`query { publicMedia(input:{id:%q,locale:FR_FR}) { id }}`, mediaID)
	require.Contains(t, string(anonymous.reply(t, missing).body), `"publicMedia":null`)

	admin := fixture.database.admin
	_, err := admin.Exec(t.Context(), "UPDATE public.locales SET enabled=false WHERE code='de-DE'")
	require.NoError(t, err)
	require.Contains(t, string(anonymous.reply(t, query).body), `"publicMedia":null`)

	_, err = admin.Exec(t.Context(), "UPDATE public.locales SET enabled=true WHERE code='de-DE'")
	require.NoError(t, err)
	_, err = admin.Exec(t.Context(),
		"UPDATE public.media SET deleted_at=statement_timestamp(), updated_at=statement_timestamp() WHERE id=$1", mediaID)
	require.NoError(t, err)
	require.Contains(t, string(anonymous.reply(t, query).body), `"publicMedia":null`)
}

func seedPublicMedia(t *testing.T, fixture *oryFixture, actor string) string {
	t.Helper()

	var mediaID, blobID string

	ctx := t.Context()
	admin := fixture.database.admin

	err := admin.QueryRow(ctx, `INSERT INTO public.media_blobs (id,sha256_digest,byte_length,mime_type,width,height)
	    VALUES (uuidv7(),$1,42,'image/png',12,8) RETURNING id::text`, make([]byte, 32)).Scan(&blobID)
	require.NoError(t, err)
	err = admin.QueryRow(ctx, `INSERT INTO public.media (id,blob_id,original_filename,created_by)
	    VALUES (uuidv7(),$1,'fixture.png',$2) RETURNING id::text`, blobID, actor).Scan(&mediaID)
	require.NoError(t, err)

	seedPublicMediaLocale(t, admin, mediaID, actor, "de-DE", fixturePublicAlt)
	seedPublicMediaLocale(t, admin, mediaID, actor, "en-US", "Default fallback text")

	return mediaID
}

func seedPublicMediaLocale(t *testing.T, admin *pgx.Conn, mediaID, actor, locale, alt string) {
	t.Helper()

	_, err := admin.Exec(t.Context(), `WITH generated AS MATERIALIZED (SELECT uuidv7() AS revision_id),
	    change AS (INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
	        VALUES (uuidv7(),$2,4,1,1,uuidv7()) RETURNING id),
	    head AS (INSERT INTO public.media_translations
	        (media_id,locale,alt_text,caption,origin,row_version,current_revision_id)
	        SELECT $1,$4,$3,'',1,1,revision_id FROM generated RETURNING current_revision_id)
	    INSERT INTO public.media_translation_revisions (id,media_id,locale,row_version,change_id,alt_text,caption)
	    SELECT head.current_revision_id,$1,$4,1,change.id,$3,'' FROM head CROSS JOIN change`,
		mediaID, actor, alt, locale)
	require.NoError(t, err)
}

func changePublicMediaText(t *testing.T, admin *pgx.Conn, mediaID, actor string) {
	t.Helper()

	_, err := admin.Exec(t.Context(), `WITH change AS (
	    INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
	    VALUES (uuidv7(),$2,4,2,1,uuidv7()) RETURNING id
	), head AS (
	    UPDATE public.media_translations SET alt_text=$3,current_revision_id=uuidv7(),row_version=2
	    WHERE media_id=$1 AND locale='de-DE' RETURNING current_revision_id, alt_text, caption
	)
	INSERT INTO public.media_translation_revisions (id,media_id,locale,row_version,change_id,alt_text,caption)
	SELECT head.current_revision_id,$1,'de-DE',2,change.id,head.alt_text,head.caption FROM head CROSS JOIN change`,
		mediaID, actor, "Ein neuer Text")
	require.NoError(t, err)
}
