//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestAuthorRetirementAndRestoreRejectRetainedPostReference(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newAuthorSharedStoreFixture(ctx, t, role)
	created := fixture.createAuthor(ctx, t, "Retirement guard")
	target := content.AuthorSharedTarget{
		AuthorID: created.AuthorID, ExpectedRevisionID: created.GlobalRevisionID, ExpectedVersion: 1,
	}
	retire, err := content.NewAuthorSharedRetire(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	retired, err := fixture.shared.Apply(ctx, fixture.scope, retire)
	require.NoError(t, err)

	target.ExpectedRevisionID, target.ExpectedVersion = retired.State.Head.RevisionID, retired.State.Head.Version
	restore, err := content.NewAuthorSharedRestore(sharedFixtureCommandID(t), target, created.GlobalRevisionID)
	require.NoError(t, err)
	restored, err := fixture.shared.Apply(ctx, fixture.scope, restore)
	require.NoError(t, err)

	addRetainedPostAuthor(ctx, t, role, created.AuthorID)
	assertRetainedAuthorRejectsTransitions(ctx, t, fixture, retired, restored)
}

func addRetainedPostAuthor(ctx context.Context, t *testing.T, role apiRoleFixture, author identifier.ID) {
	t.Helper()

	service, scope := newPostCreationServiceFixture(ctx, t, role)
	translation, err := content.NewPostTranslation(locale.English, "Heading", "Initial draft")
	require.NoError(t, err)

	var input content.PostCreationInput

	input.Translation, input.Slug = translation, "retained-author-post"
	input.AuthorIDs = []identifier.ID{author}
	command, err := content.NewPostCreation(sharedFixtureCommandID(t), input)
	require.NoError(t, err)
	_, err = service.Create(ctx, scope, command)
	require.NoError(t, err)
}

func assertRetainedAuthorRejectsTransitions(
	ctx context.Context, t *testing.T, fixture authorSharedStoreFixture,
	retired, current application.AuthorSharedReceipt,
) {
	t.Helper()

	target := content.AuthorSharedTarget{
		AuthorID: current.AuthorID, ExpectedRevisionID: current.State.Head.RevisionID,
		ExpectedVersion: current.State.Head.Version,
	}
	retire, err := content.NewAuthorSharedRetire(sharedFixtureCommandID(t), target)
	require.NoError(t, err)
	restore, err := content.NewAuthorSharedRestore(sharedFixtureCommandID(t), target, retired.State.Head.RevisionID)
	require.NoError(t, err)

	for _, command := range []content.AuthorSharedCommand{retire, restore} {
		receipt, applyErr := fixture.shared.Apply(ctx, fixture.scope, command)
		require.ErrorIs(t, applyErr, application.ErrAuthorSharedReferenced)
		require.Zero(t, receipt)
	}

	row, err := sqlgen.New(fixture.role.database.connection).LockAuthorForSharedWrite(ctx,
		sqlPublishFixtureID(current.AuthorID))
	require.NoError(t, err)
	require.False(t, row.Retired)
	require.Equal(t, current.State.Head.Version, row.RowVersion)
}

func TestAuthorRetirementWaitsForConcurrentCanonicalMembership(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	role := authorCreationStoreFixture(t)
	fixture := newAuthorSharedStoreFixture(ctx, t, role)
	created := fixture.createAuthor(ctx, t, "Concurrent membership")
	owner := role.database.connection
	observer := apiRoleConnection(t, role.database.address)
	reference, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = reference.Rollback(context.WithoutCancel(ctx)) }()

	post, _ := insertPostRevision(t, reference)
	revision := insertPostGlobalRevision(t, reference, post, 1)
	insertCanonicalMembership(ctx, t, reference, revision, created.AuthorID.String())

	retirement, err := role.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = retirement.Rollback(context.WithoutCancel(ctx)) }()

	_, err = sqlgen.New(retirement).LockAuthorForSharedWrite(ctx, sqlPublishFixtureID(created.AuthorID))
	require.NoError(t, err)

	retire := func() error {
		_, updateErr := retirement.Exec(ctx, "UPDATE public.authors SET deleted_at = updated_at WHERE id = $1",
			created.AuthorID.String())

		return wrapPostReferenceFixtureError(updateErr)
	}
	assertReferenceRaceLoser(ctx, t, reference, role.connection, observer, retire,
		"23001", "post_global_revision_authors_live_target_fk")
	require.NoError(t, retirement.Rollback(ctx))

	var live bool

	err = owner.QueryRow(ctx, "SELECT deleted_at IS NULL FROM public.authors WHERE id = $1",
		created.AuthorID.String()).Scan(&live)
	require.NoError(t, err)
	require.True(t, live)
}

func insertCanonicalMembership(
	ctx context.Context, t *testing.T, transaction pgx.Tx, revision, author string,
) {
	t.Helper()

	_, err := transaction.Exec(ctx, `INSERT INTO public.post_global_revision_authors (
		revision_id, author_id, position, relation_count
	) VALUES ($1, $2, 0, 1)`, revision, author)
	require.NoError(t, err)
}

func TestAuthorRetirementReferenceUpgradePreservesMembership(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixtureAt(t, acceptanceBeforePostAuthorReferences)
	ctx := t.Context()
	owner := database.connection
	requireAuthorFixtureSchema(t, owner, "20261113002400")
	transaction, err := owner.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(context.WithoutCancel(ctx)) }()

	_, err = transaction.Exec(ctx, userFixtureSQL)
	require.NoError(t, err)

	author := insertAuthorSchema(t, transaction, "existing-linked-author")
	post, _ := insertPostRevision(t, transaction)
	revision := insertPostGlobalRevision(t, transaction, post, 1)
	insertCanonicalMembership(ctx, t, transaction, revision, author)
	require.NoError(t, transaction.Commit(ctx))

	applyAcceptanceMigrations(t, database.address, acceptanceNextMigration)
	requireAuthorFixtureSchema(t, owner, "20261113002500")

	var retained string

	err = owner.QueryRow(ctx, "SELECT author_id::text FROM public.post_global_revision_authors WHERE revision_id = $1",
		revision).Scan(&retained)
	require.NoError(t, err)
	require.Equal(t, author, retained)

	_, err = owner.Exec(ctx, "UPDATE public.authors SET deleted_at = updated_at WHERE id = $1", author)
	requireJobSQLState(t, err, "23001")
}
