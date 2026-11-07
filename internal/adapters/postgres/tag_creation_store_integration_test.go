//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagCreationCommitsAndReplaysThroughRestrictedRole(t *testing.T) {
	t.Parallel()

	for name, role := range map[string]identity.Role{"OWNER": identity.Owner, "EDITOR": identity.Editor} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			verifyRestrictedTagCreation(t, role)
		})
	}
}

func verifyRestrictedTagCreation(t *testing.T, role identity.Role) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	_, err := fixture.database.connection.Exec(ctx, "UPDATE public.cms_users SET user_role = $1", int16(role))
	require.NoError(t, err)
	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	service, err := application.NewTagCreationService(postgres.NewTagCreationStore(pool))
	require.NoError(t, err)

	command := sharedFixtureCommandID(t)
	request := tagCreationRequest(t, command, "Go_18", "Language")
	receipt, err := service.Create(ctx, scope, request)
	require.NoError(t, err)
	assertTagCreationBundle(ctx, t, fixture, receipt)

	replayed, err := service.Create(ctx, scope, request)
	require.NoError(t, err)
	assert.Equal(t, receipt, replayed)

	changed := tagCreationRequest(t, command, "Go_18", "Different title")
	_, err = service.Create(ctx, scope, changed)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	duplicate := tagCreationRequest(t, sharedFixtureCommandID(t), "Go_18", "Duplicate")
	_, err = service.Create(ctx, scope, duplicate)
	require.ErrorIs(t, err, application.ErrTagIdentifierTaken)
	assertTagCreationBundle(ctx, t, fixture, receipt)

	_, err = fixture.database.connection.Exec(ctx, "UPDATE public.cms_users SET active = false")
	require.NoError(t, err)
	denied, err := service.Create(ctx, scope, request)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, denied)
}

func tagCreationRequest(t *testing.T, command identifier.ID, name, title string) content.TagCreation {
	t.Helper()

	tag, err := content.NewTagIdentifier(name)
	require.NoError(t, err)
	translation, err := content.NewTagTranslation(locale.English, title)
	require.NoError(t, err)
	request, err := content.NewTagCreation(command, tag, translation)
	require.NoError(t, err)

	return request
}

func assertTagCreationBundle(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, receipt application.TagCreationReceipt,
) {
	t.Helper()

	var tags, changes, audits, receipts, projections int

	err := fixture.database.connection.QueryRow(ctx, `SELECT
        (SELECT count(*) FROM public.tags),
        (SELECT count(*) FROM public.metadata_changes WHERE subject_kind = 2),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 7 AND target_tag_id = $1),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 7 AND result_tag_id = $1),
        (SELECT count(*) FROM public.search_documents WHERE subject_kind = 3 AND subject_id = $1
            AND tag_global_revision_id = $2 AND tag_locale_revision_id = $3 AND locale = 'en-US'
            AND body_text = 'Go_18' AND display_title = 'Language')`,
		receipt.TagID.String(), receipt.GlobalRevisionID.String(), receipt.LocaleRevisionID.String()).
		Scan(&tags, &changes, &audits, &receipts, &projections)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 1, 1, 1, 1}, []int{tags, changes, audits, receipts, projections})
}
