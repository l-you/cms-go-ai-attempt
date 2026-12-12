//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminExternalLinkNativeGraphQLReadsStoredHeads(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	session := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	bearer := authorCreationHTTP{endpoint: endpoint, token: session.token, origin: "", cookies: nil}
	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	create := nativeCreateExternalLinkQuery(authorCreateClientID, nativeLinkIRI, nativeLinkTitle)
	receipt := readNativeExternalLinkReceipt(t, bearer.reply(t, create))

	query := nativeAdminExternalLinkQuery(receipt.ExternalLinkID, "UK_UA")
	assert.Contains(t, string(public.reply(t, query).body), `"code":"UNAUTHENTICATED"`)
	live := bearer.reply(t, query)
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminExternalLink":{"id":%q,"targetUrl":%q,"retired":false,
        "head":{"revisionId":%q,"version":"1"},"translation":{"locale":"UK_UA","title":%q,
        "head":{"revisionId":%q,"version":"1"}}}}}`, receipt.ExternalLinkID, nativeLinkURI,
		receipt.GlobalRevisionID, nativeLinkTitle, receipt.LocaleRevisionID), string(live.body))
	assert.Contains(t, string(bearer.reply(t, nativeAdminExternalLinkQuery(receipt.ExternalLinkID, "EN_US")).body),
		`"translation":null`)
	assert.JSONEq(t, `{"data":{"adminExternalLink":null}}`,
		string(bearer.reply(t, nativeAdminExternalLinkQuery(receipt.GlobalRevisionID, "UK_UA")).body))

	_, err := fixture.database.admin.Exec(t.Context(), "UPDATE public.locales SET enabled = false WHERE code = 'uk-UA'")
	require.NoError(t, err)
	assert.JSONEq(t, string(live.body), string(bearer.reply(t, query).body))
	assertNativeRetiredExternalLink(t, fixture, bearer, actor, receipt)
}

func assertNativeRetiredExternalLink(
	t *testing.T, fixture *oryFixture, bearer authorCreationHTTP, actor string, receipt nativeExternalLinkReceipt,
) {
	t.Helper()

	var retiredRevision string

	err := fixture.database.admin.QueryRow(t.Context(), `WITH change AS (
        INSERT INTO public.metadata_changes (id, actor_id, subject_kind, action, origin, command_id)
        VALUES (uuidv7(), $1, 3, 4, 1, gen_random_uuid()) RETURNING id
    ), head AS (
        UPDATE public.external_links SET deleted_at = statement_timestamp(), updated_at = statement_timestamp(),
            row_version = row_version + 1, current_revision_id = uuidv7()
        WHERE id = $2 RETURNING id, target_url, row_version, current_revision_id, deleted_at
    )
    INSERT INTO public.external_link_revisions (id, external_link_id, row_version, change_id, target_url, deleted_at)
    SELECT head.current_revision_id, head.id, head.row_version, change.id, head.target_url,
        head.deleted_at FROM head CROSS JOIN change RETURNING id::text`, actor, receipt.ExternalLinkID).
		Scan(&retiredRevision)
	require.NoError(t, err)

	query := nativeAdminExternalLinkQuery(receipt.ExternalLinkID, "UK_UA")
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminExternalLink":{"id":%q,"targetUrl":%q,"retired":true,
        "head":{"revisionId":%q,"version":"2"},"translation":{"locale":"UK_UA","title":%q,
        "head":{"revisionId":%q,"version":"1"}}}}}`, receipt.ExternalLinkID, nativeLinkURI,
		retiredRevision, nativeLinkTitle, receipt.LocaleRevisionID), string(bearer.reply(t, query).body))

	index := bearer.reply(t, `{adminExternalLinks(locale:UK_UA,first:1) { entries { id title retired } }}`)
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminExternalLinks":{"entries":[{"id":%q,"title":%q,"retired":true}]}}}`,
		receipt.ExternalLinkID, nativeLinkTitle), string(index.body))
	assertNativeExternalLinkHistory(t, bearer, receipt, retiredRevision)
	assertNativeExternalLinkSnapshots(t, bearer, receipt, retiredRevision)
}

func nativeAdminExternalLinkQuery(id, code string) string {
	return fmt.Sprintf(`{adminExternalLink(selector:{id:%q,locale:%s}) {
        id targetUrl retired head { revisionId version } translation { locale title head { revisionId version } }
    }}`, id, code)
}
