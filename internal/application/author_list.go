package application

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrInvalidAuthorListPage identifies an invalid locale, page size or continuation.
var ErrInvalidAuthorListPage = errors.New("invalid author list page")

// AdminAuthorListEntry is the shared identity and optional exact-locale display name.
type AdminAuthorListEntry struct {
	ID      identifier.ID
	Slug    string
	Name    *string
	Retired bool
}

// AdminAuthorListPage contains one bounded page ordered by stable author ID.
type AdminAuthorListPage struct {
	Entries     []AdminAuthorListEntry
	EndCursor   *string
	HasNextPage bool
}

// List authorizes the editorial index and validates its locale-bound continuation.
func (service *AdminAuthors) List(
	ctx context.Context, authorization Authorization, code locale.Code, first int, after *string,
) (AdminAuthorListPage, error) {
	err := requireAuthorRead(ctx, authorization)
	if err != nil {
		return AdminAuthorListPage{}, err
	}

	canonical, _ := locale.Parse(string(code))
	if canonical == "" || first < 1 || first > MaxAuthorPageSize {
		return AdminAuthorListPage{}, ErrInvalidAuthorListPage
	}

	afterID, err := decodeAuthorListCursor(canonical, after)
	if err != nil {
		return AdminAuthorListPage{}, err
	}

	entries, err := service.store.ListAdminAuthors(ctx, canonical, afterID, int32(first)+1)
	if err != nil {
		return AdminAuthorListPage{}, fmt.Errorf("list editorial authors: %w", err)
	}

	page := AdminAuthorListPage{Entries: entries, EndCursor: nil, HasNextPage: len(entries) > first}
	if page.HasNextPage {
		page.Entries = entries[:first]
	}

	if len(page.Entries) != 0 {
		cursor := encodeAuthorListCursor(canonical, page.Entries[len(page.Entries)-1].ID)
		page.EndCursor = &cursor
	}

	return page, nil
}

func authorListCursorPrefix(code locale.Code) string {
	return "authors:1:" + string(code) + ":"
}

func encodeAuthorListCursor(code locale.Code, authorID identifier.ID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(authorListCursorPrefix(code) + authorID.String()))
}

func decodeAuthorListCursor(code locale.Code, after *string) (identifier.ID, error) {
	if after == nil {
		var first identifier.ID

		return first, nil
	}

	const uuidLength = 36

	prefix := authorListCursorPrefix(code)
	if len(*after) != base64.RawURLEncoding.EncodedLen(len(prefix)+uuidLength) {
		return identifier.ID{}, ErrInvalidAuthorListPage
	}

	raw, err := base64.RawURLEncoding.Strict().DecodeString(*after)
	if err != nil {
		return identifier.ID{}, ErrInvalidAuthorListPage
	}

	value := strings.TrimPrefix(string(raw), prefix)

	authorID, err := identifier.Parse(value)
	if err != nil || !authorID.IsV7() || encodeAuthorListCursor(code, authorID) != *after {
		return identifier.ID{}, ErrInvalidAuthorListPage
	}

	return authorID, nil
}
