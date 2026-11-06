package content

import (
	"strings"
	"unicode/utf8"
)

func validPostgresText(text string) bool {
	return utf8.ValidString(text) && !strings.ContainsRune(text, 0)
}
