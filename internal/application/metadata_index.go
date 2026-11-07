package application

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errInvalidMetadataIndexPage = errors.New("invalid metadata index page")

type metadataIndexEntry interface {
	metadataIndexID() identifier.ID
}

type metadataIndexRequest struct {
	kind    metadataIndexKind
	code    locale.Code
	first   int
	maximum int
	after   *string
}

type metadataIndexPage[E metadataIndexEntry] struct {
	entries []E
	cursor  *string
	more    bool
}

func readMetadataIndex[E metadataIndexEntry](
	ctx context.Context, authorization Authorization, request metadataIndexRequest,
	list func(context.Context, locale.Code, identifier.ID, int32) ([]E, error),
) (metadataIndexPage[E], error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return metadataIndexPage[E]{}, err
	}

	code, _ := locale.Parse(string(request.code))

	limit, valid := metadataIndexLimit(request.first, request.maximum)
	if code == "" || !valid || metadataIndexCursorPrefix(request.kind, code) == "" {
		return metadataIndexPage[E]{}, errInvalidMetadataIndexPage
	}

	afterID, valid := decodeMetadataIndexCursor(request.kind, code, request.after)
	if !valid {
		return metadataIndexPage[E]{}, errInvalidMetadataIndexPage
	}

	entries, err := list(ctx, code, afterID, limit)
	if err != nil {
		return metadataIndexPage[E]{}, fmt.Errorf("read metadata index: %w", err)
	}

	page := metadataIndexPage[E]{entries: entries, cursor: nil, more: len(entries) > request.first}
	if page.more {
		page.entries = entries[:request.first]
	}

	if len(page.entries) != 0 {
		last := page.entries[len(page.entries)-1].metadataIndexID()
		cursor := encodeMetadataIndexCursor(request.kind, code, last)
		page.cursor = &cursor
	}

	return page, nil
}

func metadataIndexLimit(first, maximum int) (int32, bool) {
	if first < 1 || first > maximum || first >= math.MaxInt32 {
		return 0, false
	}

	return int32(first) + 1, true
}
