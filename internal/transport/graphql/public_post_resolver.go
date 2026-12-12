package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

func (query *queryResolver) PublicPostBySlug(
	ctx context.Context, slug string, locale model.Locale,
) (*model.PublicPostRoute, error) {
	if query.posts == nil {
		return nil, internalFaultError{}
	}

	route, found, err := query.posts.BySlug(ctx, slug, coreLocale(locale))
	if err != nil {
		return nil, fmt.Errorf("read public post route: %w", err)
	}

	if !found {
		var absent *model.PublicPostRoute

		return absent, nil
	}

	if route.Post == nil {
		return &model.PublicPostRoute{
			Post: nil, Redirect: &model.PublicPostRedirect{Slug: route.RedirectSlug, Locale: locale},
		}, nil
	}

	post := route.Post

	kind := model.PostKindShort
	if post.Kind == content.KindLong {
		kind = model.PostKindLong
	}

	snapshot := &model.PublicPost{
		ID: post.ID.Bytes(), Locale: locale, Slug: post.Slug, Title: post.Title, Markdown: post.Markdown,
		Kind: kind, FirstPublishedAt: post.FirstPublishedAt, SeoTitle: post.SEOTitle,
		SeoDescription: post.SEODescription, SeoMediaID: nil, AttachmentID: nil,
	}
	assignEditorID(&snapshot.SeoMediaID, post.SEOMedia)
	assignEditorID(&snapshot.AttachmentID, post.Attachment)

	return &model.PublicPostRoute{Post: snapshot, Redirect: nil}, nil
}
