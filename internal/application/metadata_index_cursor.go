package application

import (
	"encoding/base64"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

type metadataIndexKind uint8

const (
	authorMetadataIndex metadataIndexKind = 1
	tagMetadataIndex    metadataIndexKind = 2
)

func metadataIndexCursorPrefix(kind metadataIndexKind, code locale.Code) string {
	switch kind {
	case authorMetadataIndex:
		return "authors:1:" + string(code) + ":"
	case tagMetadataIndex:
		return "tags:1:" + string(code) + ":"
	default:
		return ""
	}
}

func encodeMetadataIndexCursor(kind metadataIndexKind, code locale.Code, id identifier.ID) string {
	return base64.RawURLEncoding.EncodeToString([]byte(metadataIndexCursorPrefix(kind, code) + id.String()))
}

func decodeMetadataIndexCursor(kind metadataIndexKind, code locale.Code, after *string) (identifier.ID, bool) {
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
