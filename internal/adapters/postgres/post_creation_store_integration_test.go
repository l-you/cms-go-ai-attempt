//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/markdown"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestCreatePostRestrictedStore(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := newPostCreationServiceFixture(ctx, t, fixture)
	command := restrictedPostCreation(t, fixture)

	created, err := service.Create(ctx, scope, command)
	diagnostic, _ := errors.AsType[*pgconn.PgError](err)
	require.NoError(t, err, "owned database diagnostic: %v", diagnostic)
	require.True(t, created.GlobalRevisionID.IsV7())
	require.True(t, created.RevisionID.IsV7())

	replayed, err := service.Create(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, created, replayed)

	input := command.Input()
	input.Slug = "changed"
	conflict, err := content.NewPostCreation(command.CommandID(), input)
	require.NoError(t, err)

	_, err = service.Create(ctx, scope, conflict)
	require.ErrorIs(t, err, application.ErrCommandConflict)

	collision, err := content.NewPostCreation(sharedFixtureCommandID(t), command.Input())
	require.NoError(t, err)

	rejected, err := service.Create(ctx, scope, collision)
	require.ErrorIs(t, err, application.ErrPostDraftSlugTaken)
	require.Zero(t, rejected)

	_, err = fixture.database.connection.Exec(ctx,
		"UPDATE public.cms_users SET active = false WHERE id = $1", acceptanceActorID)
	require.NoError(t, err)

	denied, err := service.Create(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrForbidden)
	require.Zero(t, denied)
}

func newPostCreationServiceFixture(
	ctx context.Context, t *testing.T, fixture apiRoleFixture,
) (*application.PostCreationService, *application.AuthScope) {
	t.Helper()

	_, scope := authorCreationStore(ctx, t, fixture)
	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostCreationService(postgres.NewPostCreationStore(pool), markdown.References)
	require.NoError(t, err)

	return service, scope
}

func restrictedPostCreation(t *testing.T, fixture apiRoleFixture) content.PostCreation {
	t.Helper()

	transaction, err := fixture.database.connection.Begin(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { rollbackProvisionWriter(t, transaction) })

	authorID := insertAuthorSchema(t, transaction, "restricted-post-author")
	require.NoError(t, transaction.Commit(t.Context()))

	author, err := identifier.Parse(authorID)
	require.NoError(t, err)
	translation, err := content.NewPostTranslation(locale.English, "Heading", "Initial draft")
	require.NoError(t, err)

	var input content.PostCreationInput

	input.Translation, input.Slug = translation, "restricted-post"
	input.AuthorIDs = []identifier.ID{author}

	command, err := content.NewPostCreation(sharedFixtureCommandID(t), input)
	require.NoError(t, err)

	return command
}
