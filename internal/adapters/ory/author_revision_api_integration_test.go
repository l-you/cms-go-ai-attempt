//go:build integration

package ory_test

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAdminAuthorRevisionNativeGraphQL(t *testing.T) {
	t.Parallel()

	native := startOryFixture(t)
	editor := native.createPasswordIdentity(t)
	authenticated := native.loginNative(t, editor)
	fixture, _ := isolateProvisionCMS(t, native)
	actor := insertIsolatedMapping(t, fixture, editor, identity.Editor)
	endpoint, _ := startProvisionAPIProcess(t, fixture)
	request := authorCreationHTTP{endpoint: endpoint, token: authenticated.token, origin: "", cookies: nil}
	create := nativeAuthorCreateQuery(actor, authorCreateClientID, "Revision Author", "Original")
	receipt := readNativeAuthorReceipt(t, request.reply(t, create))
	editedID, restoredID := restoreFixtureAuthorText(t, fixture, actor, receipt)
	shared := fmt.Sprintf("{id:%q}", receipt.AuthorID)
	localized := fmt.Sprintf("{id:%q,locale:EN_US}", receipt.AuthorID)

	global := request.reply(t, nativeAuthorRevisionQuery(shared, receipt.GlobalRevisionID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminAuthorRevision":{
        "summary":{"head":{"revisionId":%q,"version":"1"},"action":"CREATE"},"restoredFrom":null,
        "shared":{"slug":"revision-author","userId":%q,"retired":false,"avatar":null},"translation":null}}}`,
		receipt.GlobalRevisionID, actor), string(global.body))

	edited := request.reply(t, nativeAuthorRevisionQuery(localized, editedID))
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminAuthorRevision":{
        "summary":{"head":{"revisionId":%q,"version":"2"},"action":"UPDATE"},"restoredFrom":null,
        "shared":null,"translation":{"locale":"EN_US","name":"Edited","bio":"New bio"}}}}`,
		editedID), string(edited.body))

	localQuery := nativeAuthorRevisionQuery(localized, restoredID)
	local := request.reply(t, localQuery)
	assert.JSONEq(t, fmt.Sprintf(`{"data":{"adminAuthorRevision":{
        "summary":{"head":{"revisionId":%q,"version":"3"},"action":"RESTORE"},
        "restoredFrom":{"revisionId":%q,"version":"1"},"shared":null,
        "translation":{"locale":"EN_US","name":"Original","bio":null}}}}`,
		restoredID, receipt.LocaleRevisionID), string(local.body))

	for _, scope := range []string{shared, fmt.Sprintf("{id:%q,locale:UK_UA}", receipt.AuthorID),
		fmt.Sprintf("{id:%q,locale:EN_US}", actor)} {
		reply := request.reply(t, nativeAuthorRevisionQuery(scope, restoredID))
		assert.JSONEq(t, `{"data":{"adminAuthorRevision":null}}`, string(reply.body))
	}

	public := authorCreationHTTP{endpoint: endpoint, token: "", origin: "", cookies: nil}
	assert.Contains(t, string(public.reply(t, localQuery).body), `"code":"UNAUTHENTICATED"`)
}

func nativeAuthorRevisionQuery(scope, revision string) string {
	return fmt.Sprintf(`{adminAuthorRevision(selector:{scope:%s,revisionId:%q}){
        summary{head{revisionId version}action}restoredFrom{revisionId version}
        shared{slug userId retired avatar{id}}translation{locale name bio}
    }}`, scope, revision)
}

func restoreFixtureAuthorText(
	t *testing.T, fixture *oryFixture, actor string, receipt nativeAuthorReceipt,
) (string, string) {
	t.Helper()

	var source, change, revision, command, authorID, actorID, emptySource pgtype.UUID

	database := fixture.database.admin

	require.NoError(t, authorID.Scan(receipt.AuthorID))
	require.NoError(t, actorID.Scan(actor))
	err := database.QueryRow(t.Context(), `SELECT change_id, uuidv7() AS new_change,
        uuidv7() AS new_revision, gen_random_uuid()
        FROM public.author_translation_revisions WHERE id = $1`, receipt.LocaleRevisionID).
		Scan(&source, &change, &revision, &command)
	require.NoError(t, err)

	queries := sqlgen.New(database)
	input := sqlgen.SaveAuthorTranslationRevisionParams{
		Name: "Edited", Bio: pgtype.Text{String: "New bio", Valid: true}, SourceChangeID: emptySource,
		AuthorID: authorID, Locale: "en-US", RevisionID: revision, ExpectedVersion: 1,
		ChangeID: change, ActorID: actorID, CommandID: command,
	}
	edited, err := queries.SaveAuthorTranslationRevision(t.Context(), input)
	require.NoError(t, err)
	err = database.QueryRow(t.Context(), "SELECT uuidv7() AS new_change, uuidv7() AS new_revision, gen_random_uuid()").
		Scan(&input.ChangeID, &input.RevisionID, &input.CommandID)
	require.NoError(t, err)

	input.ExpectedVersion = 2
	input.SourceChangeID = source
	restored, err := queries.SaveAuthorTranslationRevision(t.Context(), input)
	require.NoError(t, err)

	return edited.RevisionID.String(), restored.RevisionID.String()
}
