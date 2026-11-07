package content

import (
	"encoding/binary"
	"strings"
	"unicode/utf8"
)

func validPostgresText(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}

func appendFingerprintText(body []byte, value string) []byte {
	return append(binary.AppendUvarint(body, uint64(len(value))), value...)
}
