package application

import (
	"encoding/base64"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func metadataIndexCursorPrefix(kind metadataSubject, code locale.Code) string {
	switch kind {
	case authorMetadataSubject:
		return "authors:1:" + string(code) + ":"
	case tagMetadataSubject:
		return "tags:1:" + string(code) + ":"
	case externalLinkMetadataSubject:
		return "external-links:1:" + string(code) + ":"
	case mediaMetadataSubject:
		return "media:1:" + string(code) + ":"
	case postMetadataSubject:
		// Post indexes use a separate filter.
		fallthrough
	default:
		return ""
	}
}

func encodeMetadataIndexCursor(kind metadataSubject, code locale.Code, id identifier.ID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(metadataIndexCursorPrefix(kind, code) + id.String()))
}

func decodeMetadataIndexCursor(kind metadataSubject, code locale.Code, after *string) (identifier.ID, bool) {
	if after == nil {
		var first identifier.ID

		return first, true
	}

	const uuidLength = 36

	prefix := metadataIndexCursorPrefix(kind, code)
	if prefix == "" || len(*after) != base64.RawURLEncoding.EncodedLen(len(prefix)+uuidLength) {
		return identifier.ID{}, false
	}

	raw, err := base64.RawURLEncoding.Strict().DecodeString(*after)
	if err != nil {
		return identifier.ID{}, false
	}

	id, err := identifier.Parse(strings.TrimPrefix(string(raw), prefix))
	if err != nil || !id.IsV7() || encodeMetadataIndexCursor(kind, code, id) != *after {
		return identifier.ID{}, false
	}

	return id, true
}
