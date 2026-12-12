package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPublicPostRow = errors.New("invalid published post row")

// PublicPostReader loads published post data through the API role.
type PublicPostReader struct{ queries *sqlgen.Queries }

// NewPublicPostReader binds public reads to the restricted query executor.
func NewPublicPostReader(database sqlgen.DBTX) *PublicPostReader {
	return &PublicPostReader{queries: sqlgen.New(database)}
}

// FindPublicPostRoute looks up one route and exposes only its expected public variant.
func (reader *PublicPostReader) FindPublicPostRoute(
	ctx context.Context, slug string, code locale.Code,
) (application.PublicPostRoute, bool, error) {
	row, err := reader.queries.FindPublicPostRoute(ctx, sqlgen.FindPublicPostRouteParams{
		Locale: string(code), Slug: slug,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.PublicPostRoute

		return absent, false, nil
	}

	if err != nil {
		return application.PublicPostRoute{}, false, fmt.Errorf("query published post: %w", connectionError{cause: err})
	}

	if row.IsRedirect {
		return application.PublicPostRoute{Post: nil, RedirectSlug: row.CanonicalSlug}, true, nil
	}

	post, err := mapPublicPost(row)
	if err != nil {
		return application.PublicPostRoute{}, false, err
	}

	return application.PublicPostRoute{Post: post, RedirectSlug: ""}, true, nil
}

func mapPublicPost(row sqlgen.FindPublicPostRouteRow) (*application.PublicPost, error) {
	kind := content.PostKind(row.PostKind)

	postID, err := identifier.FromBytes(row.ID.Bytes)
	if err != nil || !row.ID.Valid || !postID.IsV7() || !row.FirstPublishedAt.Valid ||
		row.FirstPublishedAt.InfinityModifier != pgtype.Finite || (kind != content.KindShort && kind != content.KindLong) {
		return nil, errPublicPostRow
	}

	seoMedia, err := optionalEditorID(row.SeoMediaID)
	if err != nil {
		return nil, err
	}

	attachment, err := optionalEditorID(row.AttachmentID)
	if err != nil {
		return nil, err
	}

	return &application.PublicPost{
		ID: postID, Slug: row.CanonicalSlug, Title: row.Title, Markdown: row.Content, Kind: kind,
		FirstPublishedAt: row.FirstPublishedAt.Time.UTC(), SEOTitle: optionalEditorText(row.SeoTitle),
		SEODescription: optionalEditorText(row.SeoDescription), SEOMedia: seoMedia, Attachment: attachment,
	}, nil
}
