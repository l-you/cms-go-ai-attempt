package application

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// MetadataAction matches the closed metadata_changes.action storage values.
type MetadataAction int16

// Metadata actions retain the database's stable numeric mapping.
const (
	MetadataCreate  MetadataAction = 1
	MetadataUpdate  MetadataAction = 2
	MetadataRestore MetadataAction = 3
	MetadataDelete  MetadataAction = 4
)

// MetadataHistoryEntry is a small immutable summary in one metadata scope.
type MetadataHistoryEntry struct {
	Head      MetadataHead
	Action    MetadataAction
	CreatedAt time.Time
}

// MetadataHistoryPage contains one bounded page and its continuation.
type MetadataHistoryPage struct {
	Entries     []MetadataHistoryEntry
	EndCursor   *string
	HasNextPage bool
}

var errInvalidMetadataHistoryPage = errors.New("invalid metadata history page")

type metadataHistoryRequest struct {
	scope   metadataReadScope
	first   int
	maximum int
	after   *string
}

func readMetadataHistory(
	ctx context.Context, authorization Authorization, request metadataHistoryRequest,
	list func(context.Context, MetadataHead, int32) ([]MetadataHistoryEntry, error),
) (MetadataHistoryPage, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return MetadataHistoryPage{}, err
	}

	return readAuthorizedMetadataHistory(ctx, request, list)
}

func readAuthorizedMetadataHistory(
	ctx context.Context, request metadataHistoryRequest,
	list func(context.Context, MetadataHead, int32) ([]MetadataHistoryEntry, error),
) (MetadataHistoryPage, error) {
	limit, valid := metadataPageLimit(request.first, request.maximum)
	if !valid || !request.scope.valid() {
		return MetadataHistoryPage{}, errInvalidMetadataHistoryPage
	}

	before, valid := decodeMetadataHistoryCursor(request.scope, request.after)
	if !valid {
		return MetadataHistoryPage{}, errInvalidMetadataHistoryPage
	}

	entries, err := list(ctx, before, limit)
	if err != nil {
		return MetadataHistoryPage{}, fmt.Errorf("read metadata history: %w", err)
	}

	page := MetadataHistoryPage{Entries: entries, EndCursor: nil, HasNextPage: len(entries) > request.first}
	if page.HasNextPage {
		page.Entries = entries[:request.first]
	}

	if len(page.Entries) != 0 {
		cursor := encodeMetadataHistoryCursor(request.scope, page.Entries[len(page.Entries)-1].Head)
		page.EndCursor = &cursor
	}

	return page, nil
}
