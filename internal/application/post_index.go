package application

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// MaxPostIndexPageSize bounds the number of returned entries.
const MaxPostIndexPageSize = 50

// ErrInvalidPostIndexPage identifies an invalid filter, page size or cursor.
var ErrInvalidPostIndexPage = errors.New("invalid editorial post index page")

// PostIndexFilter selects the current draft and its publication state.
type PostIndexFilter struct {
	Locale    locale.Code
	Search    string
	Kind      content.PostKind
	Published *bool
	Author    identifier.ID
	Tag       identifier.ID
}

// PostIndexPosition is the composite key of the last returned row.
type PostIndexPosition struct {
	UpdatedAt time.Time
	ID        identifier.ID
}

// PostIndexEntry summarizes the current draft in one locale.
type PostIndexEntry struct {
	Position  PostIndexPosition
	Title     string
	Slug      string
	Kind      content.PostKind
	Published bool
}

// PostIndexPage contains the current rows and continuation.
type PostIndexPage struct {
	Entries     []PostIndexEntry
	EndCursor   *string
	HasNextPage bool
}

// List checks editorial authority before applying the bounded index filter.
func (editor *PostEditor) List(
	ctx context.Context, authorization Authorization, filter PostIndexFilter, first int, after *string,
) (PostIndexPage, error) {
	err := requireEditorialRead(ctx, authorization)
	if err != nil {
		return PostIndexPage{}, err
	}

	filter.Search = strings.TrimSpace(filter.Search)

	limit, valid := metadataPageLimit(first, MaxPostIndexPageSize)
	if !valid || !utf8.ValidString(filter.Search) || !filter.valid() {
		return PostIndexPage{}, ErrInvalidPostIndexPage
	}

	scope := filter.cursorScope()

	before, valid := decodePostIndexCursor(scope, after)
	if !valid {
		return PostIndexPage{}, ErrInvalidPostIndexPage
	}

	entries, err := editor.store.ListPostIndex(ctx, filter, before, limit)
	if err != nil {
		return PostIndexPage{}, fmt.Errorf("read editorial post index: %w", err)
	}

	page := PostIndexPage{Entries: entries, EndCursor: nil, HasNextPage: len(entries) > first}
	if page.HasNextPage {
		page.Entries = entries[:first]
	}

	if len(page.Entries) != 0 {
		cursor := encodePostIndexCursor(scope, page.Entries[len(page.Entries)-1].Position)
		page.EndCursor = &cursor
	}

	return page, nil
}

func (filter PostIndexFilter) valid() bool {
	const maxSearchRunes = 100

	code, _ := locale.Parse(string(filter.Locale))

	searchValid := utf8.RuneCountInString(filter.Search) <= maxSearchRunes &&
		!strings.ContainsRune(filter.Search, 0)

	return code != "" && searchValid &&
		(filter.Kind == 0 || filter.Kind == content.KindShort || filter.Kind == content.KindLong) &&
		(!filter.Author.Valid() || filter.Author.IsV7()) && (!filter.Tag.Valid() || filter.Tag.IsV7())
}
