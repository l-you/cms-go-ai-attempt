package application

import (
	"crypto/sha256"
	"encoding/base64"
	"strconv"
	"strings"
	"time"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func (filter PostIndexFilter) cursorScope() [sha256.Size]byte {
	published := ""
	if filter.Published != nil {
		published = strconv.FormatBool(*filter.Published)
	}

	return sha256.Sum256([]byte(strings.Join([]string{
		"cms.post-index.v1", string(filter.Locale), filter.Search,
		strconv.Itoa(int(filter.Kind)), published, filter.Author.String(), filter.Tag.String(),
	}, "\x00")))
}

func encodePostIndexCursor(scope [sha256.Size]byte, position PostIndexPosition) string {
	value := base64.RawURLEncoding.EncodeToString(scope[:]) + ":" +
		position.UpdatedAt.UTC().Format(time.RFC3339Nano) + "/" + position.ID.String()

	return base64.RawURLEncoding.EncodeToString([]byte(value))
}

func decodePostIndexCursor(scope [sha256.Size]byte, after *string) (PostIndexPosition, bool) {
	var empty PostIndexPosition

	if after == nil {
		return empty, true
	}

	const maxCursorBytes = 160
	if len(*after) > maxCursorBytes {
		return empty, false
	}

	raw, err := base64.RawURLEncoding.Strict().DecodeString(*after)
	if err != nil {
		return empty, false
	}

	_, position, _ := strings.Cut(string(raw), ":")
	stamp, key, _ := strings.Cut(position, "/")

	updatedAt, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		return empty, false
	}

	id, err := identifier.Parse(key)
	if err != nil || !id.IsV7() {
		return empty, false
	}

	result := PostIndexPosition{UpdatedAt: updatedAt, ID: id}

	return result, encodePostIndexCursor(scope, result) == *after
}
