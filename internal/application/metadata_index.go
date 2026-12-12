package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errInvalidMetadataIndexPage = errors.New("invalid metadata index page")

type metadataIndexEntry interface {
	metadataIndexID() identifier.ID
}

type metadataIndexRequest struct {
	kind    metadataSubject
	code    locale.Code
	first   int
	maximum int
	after   *string
}

// MetadataIndexPage contains an ordered editorial page and its continuation.
type MetadataIndexPage[E metadataIndexEntry] struct {
	Entries     []E
	EndCursor   *string
	HasNextPage bool
}

func readMetadataIndex[E metadataIndexEntry](
	ctx context.Context, authorization Authorization, request metadataIndexRequest,
	list func(context.Context, locale.Code, identifier.ID, int32) ([]E, error),
) (MetadataIndexPage[E], error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return MetadataIndexPage[E]{}, err
	}

	return readAuthorizedMetadataIndex(ctx, request, list)
}

func readAuthorizedMetadataIndex[E metadataIndexEntry](
	ctx context.Context, request metadataIndexRequest,
	list func(context.Context, locale.Code, identifier.ID, int32) ([]E, error),
) (MetadataIndexPage[E], error) {
	code, _ := locale.Parse(string(request.code))

	limit, valid := metadataPageLimit(request.first, request.maximum)
	if code == "" || !valid || metadataIndexCursorPrefix(request.kind, code) == "" {
		return MetadataIndexPage[E]{}, errInvalidMetadataIndexPage
	}

	afterID, valid := decodeMetadataIndexCursor(request.kind, code, request.after)
	if !valid {
		return MetadataIndexPage[E]{}, errInvalidMetadataIndexPage
	}

	entries, err := list(ctx, code, afterID, limit)
	if err != nil {
		return MetadataIndexPage[E]{}, fmt.Errorf("read metadata index: %w", err)
	}

	page := MetadataIndexPage[E]{Entries: entries, EndCursor: nil, HasNextPage: len(entries) > request.first}
	if page.HasNextPage {
		page.Entries = entries[:request.first]
	}

	if len(page.Entries) != 0 {
		last := page.Entries[len(page.Entries)-1].metadataIndexID()
		cursor := encodeMetadataIndexCursor(request.kind, code, last)
		page.EndCursor = &cursor
	}

	return page, nil
}
