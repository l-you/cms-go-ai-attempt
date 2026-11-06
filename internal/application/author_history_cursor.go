package application

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

const (
	authorCursorFormat   = "1"
	authorCursorFields   = 5
	authorCursorMaxBytes = 150
)

func encodeAuthorHistoryCursor(scope AuthorHistoryScope, head AuthorHead) string {
	fields := []string{
		authorCursorFormat, scope.AuthorID.String(), string(scope.Locale),
		strconv.FormatInt(head.Version, 10), head.RevisionID.String(),
	}

	return base64.RawURLEncoding.EncodeToString([]byte(strings.Join(fields, "|")))
}

func decodeAuthorHistoryCursor(scope AuthorHistoryScope, after *string) (AuthorHead, error) {
	if after == nil {
		var first AuthorHead

		return first, nil
	}

	if len(*after) > authorCursorMaxBytes {
		return AuthorHead{}, ErrInvalidAuthorHistoryPage
	}

	raw, err := base64.RawURLEncoding.Strict().DecodeString(*after)
	if err != nil {
		return AuthorHead{}, ErrInvalidAuthorHistoryPage
	}

	fields := strings.Split(string(raw), "|")
	if len(fields) != authorCursorFields {
		return AuthorHead{}, ErrInvalidAuthorHistoryPage
	}

	version, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil || version < 1 {
		return AuthorHead{}, ErrInvalidAuthorHistoryPage
	}

	revision, err := identifier.Parse(fields[4])
	if err != nil || !revision.IsV7() {
		return AuthorHead{}, ErrInvalidAuthorHistoryPage
	}

	head := AuthorHead{RevisionID: revision, Version: version}
	// Re-encoding validates both the canonical wire form and the requested scope.
	if encodeAuthorHistoryCursor(scope, head) != *after {
		return AuthorHead{}, ErrInvalidAuthorHistoryPage
	}

	return head, nil
}
