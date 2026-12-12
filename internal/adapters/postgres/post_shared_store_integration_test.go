//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
)

func assertSharedStoreAudit(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, command content.PostSharedDraft,
) {
	t.Helper()

	var count int

	err := fixture.database.connection.QueryRow(ctx, `SELECT count(*) FROM public.audit_events
		WHERE target_post_id = $1 AND command_id = $2 AND operation_code = 14 AND action_code = 26
			AND metadata = '{}'::jsonb`, command.PostID().String(), command.CommandID().String()).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 1, count)
}

func TestSavePostSharedRestrictedStore(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	creation, scope := newPostCreationServiceFixture(ctx, t, fixture)
	initial := restrictedPostCreation(t, fixture)
	created, err := creation.Create(ctx, scope, initial)
	require.NoError(t, err)

	pool, err := postgres.Open(ctx, fixture.address, 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	service, err := application.NewPostSharedDraftService(postgres.NewPostSharedDraftStore(pool))
	require.NoError(t, err)

	var input content.PostSharedDraftInput

	input.PostID, input.ExpectedRevisionID = created.PostID, created.GlobalRevisionID
	input.AuthorIDs = initial.Input().AuthorIDs
	command, err := content.NewPostSharedDraft(sharedFixtureCommandID(t), input)
	require.NoError(t, err)

	saved, err := service.Apply(ctx, scope, command)
	diagnostic, _ := errors.AsType[*pgconn.PgError](err)
	require.NoError(t, err, "owned database diagnostic: %v", diagnostic)
	require.EqualValues(t, 2, saved.Head.Version)

	replayed, err := service.Apply(ctx, scope, command)
	require.NoError(t, err)
	require.Equal(t, saved, replayed)

	stale, err := content.NewPostSharedDraft(sharedFixtureCommandID(t), input)
	require.NoError(t, err)

	_, err = service.Apply(ctx, scope, stale)
	require.ErrorIs(t, err, application.ErrPostDraftStale)

	_, err = fixture.connection.Exec(ctx,
		"UPDATE public.posts SET deleted_at = NULL WHERE false")
	requireJobSQLState(t, err, "42501")
	assertSharedStoreAudit(ctx, t, fixture, command)
}
