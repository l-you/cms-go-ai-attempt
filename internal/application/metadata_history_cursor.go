package application

import (
	"encoding/base64"
	"strconv"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

const (
	metadataHistoryCursorFields   = 5
	metadataHistoryCursorMaxBytes = 150
)

func encodeMetadataHistoryCursor(scope metadataReadScope, head MetadataHead) string {
	fields := []string{
		metadataHistoryFormat(scope.subject), scope.id.String(), string(scope.locale),
		strconv.FormatInt(head.Version, 10), head.RevisionID.String(),
	}

	return base64.RawURLEncoding.EncodeToString([]byte(strings.Join(fields, "|")))
}

func decodeMetadataHistoryCursor(scope metadataReadScope, after *string) (MetadataHead, bool) {
	var absent MetadataHead

	if after == nil {
		return absent, true
	}

	if len(*after) > metadataHistoryCursorMaxBytes {
		return absent, false
	}

	raw, err := base64.RawURLEncoding.Strict().DecodeString(*after)
	if err != nil {
		return absent, false
	}

	fields := strings.Split(string(raw), "|")
	if len(fields) != metadataHistoryCursorFields {
		return absent, false
	}

	version, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil || version < 1 {
		return absent, false
	}

	revision, err := identifier.Parse(fields[4])
	if err != nil || !revision.IsV7() {
		return absent, false
	}

	head := MetadataHead{RevisionID: revision, Version: version}
	// Re-encoding validates both the canonical wire form and the requested scope.
	if encodeMetadataHistoryCursor(scope, head) != *after {
		return absent, false
	}

	return head, true
}

func metadataHistoryFormat(subject metadataSubject) string {
	switch subject {
	case authorMetadataSubject:
		return "1"
	case tagMetadataSubject:
		return "tags:1"
	case externalLinkMetadataSubject:
		return "links:1"
	case postMetadataSubject:
		return "posts:1"
	case mediaMetadataSubject:
		return "media:1"
	default:
		return ""
	}
}
