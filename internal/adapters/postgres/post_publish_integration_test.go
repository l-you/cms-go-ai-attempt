//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPublishPostPointers(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := newPostCreationServiceFixture(ctx, t, fixture)
	created, err := service.Create(ctx, scope, restrictedPostCreation(t, fixture))
	require.NoError(t, err)

	queries := sqlgen.New(fixture.database.connection)
	input := sqlgen.PublishPostPointersParams{
		PostID:                   pgtype.UUID{Bytes: created.PostID.Bytes(), Valid: true},
		Locale:                   string(locale.English),
		ExpectedSharedRevisionID: pgtype.UUID{Bytes: created.GlobalRevisionID.Bytes(), Valid: true},
		ExpectedLocaleRevisionID: pgtype.UUID{Bytes: created.RevisionID.Bytes(), Valid: true},
		PublishShared:            false,
	}
	assertPublicationPreconditions(ctx, t, queries, input)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")

	input.PublishShared = true
	assertPublicationRollback(ctx, t, fixture, input)
	first, err := queries.PublishPostPointers(ctx, input)
	require.NoError(t, err)
	require.True(t, first.FirstPublishedAt.Valid)
	require.Equal(t, input.ExpectedSharedRevisionID, first.PublishedGlobalRevisionID)
	require.Equal(t, input.ExpectedLocaleRevisionID, first.PublishedRevisionID)

	input.PublishShared = false
	again, err := queries.PublishPostPointers(ctx, input)
	require.NoError(t, err)
	require.Equal(t, first.FirstPublishedAt.Time, again.FirstPublishedAt.Time)
	require.Equal(t, first.PublishedGlobalRevisionID, again.PublishedGlobalRevisionID)
	assertPublishedLocale(ctx, t, fixture, input, true)
	assertPublishedRoutes(ctx, t, fixture, input)

	_, err = fixture.database.connection.Exec(ctx,
		"UPDATE public.posts SET deleted_at = updated_at WHERE id = $1", input.PostID)
	require.NoError(t, err)
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "", "")
}

func assertPublicationPreconditions(
	ctx context.Context, t *testing.T, queries *sqlgen.Queries, input sqlgen.PublishPostPointersParams,
) {
	t.Helper()

	_, err := queries.PublishPostPointers(ctx, input)
	require.ErrorIs(t, err, pgx.ErrNoRows, "first publication requires a shared revision")

	input.PublishShared = true
	stale := input
	stale.ExpectedLocaleRevisionID = input.ExpectedSharedRevisionID
	_, err = queries.PublishPostPointers(ctx, stale)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	stale = input
	stale.ExpectedSharedRevisionID = input.ExpectedLocaleRevisionID
	_, err = queries.PublishPostPointers(ctx, stale)
	require.ErrorIs(t, err, pgx.ErrNoRows)

	input.Locale = string(locale.Ukrainian)
	_, err = queries.PublishPostPointers(ctx, input)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}

func assertPublicationRollback(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams,
) {
	t.Helper()

	transaction, err := fixture.database.connection.Begin(ctx)
	require.NoError(t, err)

	defer func() { _ = transaction.Rollback(ctx) }()

	_, err = sqlgen.New(transaction).PublishPostPointers(ctx, input)
	require.NoError(t, err)
	require.NoError(t, transaction.Rollback(ctx))
	assertPublishedLocale(ctx, t, fixture, input, false)
}

func assertPublishedLocale(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams, expected bool,
) {
	t.Helper()

	var shared, localized, firstPublication bool

	err := fixture.database.connection.QueryRow(ctx, `SELECT post.published_global_revision_id IS NOT NULL,
		head.published_revision_id IS NOT NULL, post.first_published_at IS NOT NULL
		FROM public.posts AS post JOIN public.post_translations AS head ON head.post_id = post.id
		WHERE post.id = $1 AND head.locale = $2`, input.PostID, input.Locale).
		Scan(&shared, &localized, &firstPublication)
	require.NoError(t, err)
	require.Equal(t, expected, shared)
	require.Equal(t, expected, localized)
	require.Equal(t, expected, firstPublication)
}

func assertPublishedRoutes(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams,
) {
	t.Helper()

	reader := sqlgen.New(fixture.database.connection)
	assertPostRoute(ctx, t, fixture, input, "restricted-post", true, "")
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "restricted-post", "Initial draft")

	previous, previousBody := "restricted-post", "Initial draft"

	for _, slug := range []string{"second-route", "third-route"} {
		transaction, err := fixture.database.connection.Begin(ctx)
		require.NoError(t, err)

		draft := draftSQLParams(ctx, t, transaction, input.PostID.String(), input.ExpectedLocaleRevisionID.String())
		draft.Slug = slug
		draft.TargetPostIds, draft.ExternalLinkIds = []pgtype.UUID{}, []pgtype.UUID{}
		_, err = sqlgen.New(transaction).AppendPostTranslationDraft(ctx, draft)
		require.NoError(t, err)
		require.NoError(t, transaction.Commit(ctx))
		assertPostRoute(ctx, t, fixture, input, slug, false, "")
		assertPublicPostRoute(ctx, t, fixture, slug, "", "")
		assertPublicPostRoute(ctx, t, fixture, previous, previous, previousBody)

		input.ExpectedLocaleRevisionID = draft.RevisionID
		_, err = reader.PublishPostPointers(ctx, input)
		require.NoError(t, err)
		assertPostRoute(ctx, t, fixture, input, slug, true, "")
		assertPostRoute(ctx, t, fixture, input, "restricted-post", false, slug)

		previous, previousBody = slug, draft.Content
	}

	assertPostRoute(ctx, t, fixture, input, "second-route", false, "third-route")
	assertPublicPostRoute(ctx, t, fixture, "restricted-post", "third-route", "draft body")
}

func assertPostRoute(
	ctx context.Context, t *testing.T, fixture apiRoleFixture, input sqlgen.PublishPostPointersParams,
	slug string, published bool, target string,
) {
	t.Helper()

	var active bool

	var redirect string

	err := fixture.database.connection.QueryRow(ctx, `SELECT is_published, COALESCE(redirect_slug, '')
		FROM public.post_slugs WHERE post_id = $1 AND locale = $2 AND normalized_slug = $3`,
		input.PostID, input.Locale, slug).Scan(&active, &redirect)
	require.NoError(t, err)
	require.Equal(t, published, active)
	require.Equal(t, target, redirect)
}

func assertPublicPostRoute(ctx context.Context, t *testing.T, fixture apiRoleFixture, slug, canonical, body string) {
	t.Helper()

	reader := sqlgen.New(fixture.connection)
	filter := sqlgen.FindPublicPostRouteParams{Locale: string(locale.English), Slug: slug}

	route, err := reader.FindPublicPostRoute(ctx, filter)
	if canonical == "" {
		require.ErrorIs(t, err, pgx.ErrNoRows)

		return
	}

	require.NoError(t, err)
	require.Equal(t, canonical, route.CanonicalSlug)
	require.Equal(t, body, route.Content)
	require.Equal(t, slug != canonical, route.IsRedirect)

	filter.Locale = string(locale.Ukrainian)
	_, err = reader.FindPublicPostRoute(ctx, filter)
	require.ErrorIs(t, err, pgx.ErrNoRows)
}
