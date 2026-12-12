//go:build integration

package postgres_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestListPostIndexRestricted(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()

	fixture := authorCreationStoreFixture(t)
	service, scope := newPostCreationServiceFixture(ctx, t, fixture)
	command := restrictedPostCreation(t, fixture)
	first, err := service.Create(ctx, scope, command)
	require.NoError(t, err)

	tag, err := insertTagSchemaFixture(t, fixture.database, "index_tag", "Index tag", string(locale.English))
	require.NoError(t, err)

	second := createSecondIndexedPost(ctx, t, service, scope, command, tag.tagID)

	reader := sqlgen.New(fixture.connection)

	var filter sqlgen.ListPostIndexParams

	filter.Locale, filter.PageSize = string(locale.English), 1
	rows, err := reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, second.String(), rows[0].ID.String())

	filter.BeforeID, filter.BeforeUpdatedAt = rows[0].ID, rows[0].UpdatedAt
	rows, err = reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, first.PostID.String(), rows[0].ID.String())

	var (
		emptyID   pgtype.UUID
		emptyTime pgtype.Timestamptz
	)

	filter.BeforeID, filter.BeforeUpdatedAt = emptyID, emptyTime
	filter.Search = "INITIAL draft"
	rows, err = reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, first.PostID.String(), rows[0].ID.String())

	filter.Search = ""
	filter.PageSize = 10
	verifyPostIndexFilters(t, fixture, filter, tag.tagID, rows[0].ID, command.Input().AuthorIDs[0])

	filter.Locale = string(locale.Ukrainian)
	rows, err = reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Empty(t, rows)
}

func verifyPostIndexFilters(
	t *testing.T, fixture apiRoleFixture, filter sqlgen.ListPostIndexParams,
	tag, first pgtype.UUID, author identifier.ID,
) {
	t.Helper()

	ctx := t.Context()
	reader := sqlgen.New(fixture.connection)
	filter.TagID = tag
	filter.AuthorID = pgtype.UUID{Bytes: author.Bytes(), Valid: true}
	filter.Kind = pgtype.Int2{Int16: int16(content.KindLong), Valid: true}

	rows, err := reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.EqualValues(t, content.KindLong, rows[0].PostKind)
	require.False(t, rows[0].Published)

	var (
		emptyTag  pgtype.UUID
		emptyKind pgtype.Int2
	)

	filter.TagID, filter.Kind = emptyTag, emptyKind
	rows, err = reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	_, err = fixture.database.connection.Exec(ctx,
		"UPDATE public.posts SET published_global_revision_id = draft_global_revision_id WHERE id = $1", first)
	require.NoError(t, err)
	_, err = fixture.database.connection.Exec(ctx,
		"UPDATE public.post_translations SET published_revision_id = draft_revision_id WHERE post_id = $1", first)
	require.NoError(t, err)

	filter.Published = pgtype.Bool{Bool: true, Valid: true}
	rows, err = reader.ListPostIndex(ctx, filter)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, first, rows[0].ID)
	require.True(t, rows[0].Published)
}

func createSecondIndexedPost(
	ctx context.Context, t *testing.T, service *application.PostCreationService,
	scope *application.AuthScope, original content.PostCreation, tag pgtype.UUID,
) identifier.ID {
	t.Helper()

	command := original.Input()
	command.Slug = "second-post"
	tagID, err := identifier.FromBytes(tag.Bytes)
	require.NoError(t, err)

	command.TagIDs = []identifier.ID{tagID}
	command.Translation, err = content.NewPostTranslation(locale.English, "Second", strings.Repeat("x", 255))
	require.NoError(t, err)
	next, err := content.NewPostCreation(sharedFixtureCommandID(t), command)
	require.NoError(t, err)
	second, err := service.Create(ctx, scope, next)
	require.NoError(t, err)

	return second.PostID
}
