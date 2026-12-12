// Package content defines CMS content values independent of transport and storage.
package content

import "unicode/utf8"

// PostKind classifies a translation by its Unicode scalar count.
type PostKind int16

const (
	// KindShort represents content shorter than 255 Unicode scalar values.
	KindShort PostKind = 1
	// KindLong represents content containing at least 255 Unicode scalar values.
	KindLong PostKind = 2

	longPostMinLength = 255
)

// KindFromContent derives the kind of already validated UTF-8 content.
func KindFromContent(body string) PostKind {
	return kindFromLength(utf8.RuneCountInString(body))
}

func kindFromLength(length int) PostKind {
	if length < longPostMinLength {
		return KindShort
	}

	return KindLong
}
