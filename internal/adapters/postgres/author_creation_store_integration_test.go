//go:build integration

package postgres_test

import (
	"context"
	"crypto/rand"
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

func TestAuthorCreationStoreCommitsAndReplaysThroughRestrictedEditor(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := authorCreationStore(ctx, t, fixture)
	command := authorCreationRequest(t, "First author", identifier.ID{}, identifier.ID{})
	receipt, err := service.Create(ctx, scope, command)
	require.NoError(t, err)
	assert.True(t, receipt.AuthorID.IsV7())
	assert.True(t, receipt.GlobalRevisionID.IsV7())
	assert.True(t, receipt.LocaleRevisionID.IsV7())

	replayed, err := service.Create(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, receipt, replayed)

	conflicting := authorCreationRequest(t, "Changed author", command.CommandID(), identifier.ID{})
	_, err = service.Create(ctx, scope, conflicting)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	assertAuthorCreationBundle(t, fixture, receipt)

	_, err = fixture.connection.Exec(ctx, "UPDATE public.authors SET slug = 'changed'")
	requireJobSQLState(t, err, "42501")
	_, err = fixture.connection.Exec(ctx, "UPDATE public.authors SET id = uuidv7()")
	requireJobSQLState(t, err, "23001")
	_, err = fixture.connection.Exec(ctx, "DELETE FROM public.author_revisions")
	requireJobSQLState(t, err, "42501")
	_, err = fixture.database.connection.Exec(ctx, "UPDATE public.cms_users SET active = false")
	require.NoError(t, err)
	replayed, err = service.Create(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	assert.Zero(t, replayed)
}

func TestAuthorCreationStoreRollsBackSlugAndAvatarConflicts(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := authorCreationStore(ctx, t, fixture)
	command := authorCreationRequest(t, "First author", identifier.ID{}, identifier.ID{})
	receipt, err := service.Create(ctx, scope, command)
	require.NoError(t, err)

	duplicate := authorCreationRequest(t, "First author", identifier.ID{}, identifier.ID{})
	_, err = service.Create(ctx, scope, duplicate)
	require.ErrorIs(t, err, application.ErrAuthorSlugTaken)

	missingAvatar := authorCreationRequest(t, "Second author", identifier.ID{}, receipt.AuthorID)
	_, err = service.Create(ctx, scope, missingAvatar)
	require.ErrorIs(t, err, application.ErrAuthorReferenceUnavailable)
	assertAuthorCreationBundle(t, fixture, receipt)
}

func authorCreationStoreFixture(t *testing.T) apiRoleFixture {
	t.Helper()

	fixture := newAPIRoleFixture(t)
	_, err := fixture.database.connection.Exec(t.Context(), userFixtureSQL)
	require.NoError(t, err)

	return fixture
}

func authorCreationStore(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.AuthorCreationService, *application.AuthScope) {
	t.Helper()

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	require.NoError(t, postgres.NewAPIReadiness(pool).Ready(ctx))

	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	mailbox, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	session := provisionVerifiedSession(application.VerifiedIdentity{ID: external, Email: mailbox})
	auth, err := application.NewAuth(session, postgres.NewUserReader(pool))
	require.NoError(t, err)
	credential, err := application.NewBearerCredential(rand.Text())
	require.NoError(t, err)
	scope, err := application.NewAuthScope(ctx, auth, credential,
		application.AuditContext{RequestID: "owned-author-create"})
	require.NoError(t, err)
	service, err := application.NewAuthorCreationService(postgres.NewAuthorCreationStore(pool))
	require.NoError(t, err)

	return service, scope
}

func authorCreationRequest(t *testing.T, slug string, command, avatar identifier.ID) content.AuthorCreation {
	t.Helper()

	if !command.Valid() {
		var err error

		command, err = identifier.NewV7(time.Now())
		require.NoError(t, err)
	}

	user, err := identifier.Parse(acceptanceActorID)
	require.NoError(t, err)
	profile, err := content.NewAuthorProfile(slug, user, avatar)
	require.NoError(t, err)
	localized, err := content.NewAuthorTranslation(locale.English, "Author name", nil)
	require.NoError(t, err)
	request, err := content.NewAuthorCreation(command, profile, localized)
	require.NoError(t, err)

	return request
}

func assertAuthorCreationBundle(t *testing.T, fixture apiRoleFixture, receipt application.AuthorCreationReceipt) {
	t.Helper()

	var authors, changes, audits, keys, documents int

	err := fixture.database.connection.QueryRow(t.Context(), `SELECT
        (SELECT count(*) FROM public.authors),
        (SELECT count(*) FROM public.metadata_changes),
        (SELECT count(*) FROM public.audit_events WHERE operation_code = 4),
        (SELECT count(*) FROM public.idempotency_keys WHERE operation_code = 4 AND command_state = 2),
        (SELECT count(*) FROM public.search_documents WHERE subject_id = $1::uuid
            AND author_global_revision_id = $2::uuid AND author_locale_revision_id = $3::uuid)`,
		receipt.AuthorID.String(), receipt.GlobalRevisionID.String(), receipt.LocaleRevisionID.String()).
		Scan(&authors, &changes, &audits, &keys, &documents)
	require.NoError(t, err)
	assert.Equal(t, []int{1, 1, 1, 1, 1}, []int{authors, changes, audits, keys, documents})
}
