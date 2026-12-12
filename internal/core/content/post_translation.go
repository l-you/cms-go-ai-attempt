package content

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

const (
	minPostMarkdownScalars = 2
	maxPostMarkdownScalars = 10_000
	maxPostTitleScalars    = 100
)

var (
	// ErrPostTranslationLocale identifies an unsupported post locale.
	ErrPostTranslationLocale = errors.New("invalid post locale")
	// ErrPostMarkdown identifies an invalid Markdown encoding or scalar count.
	ErrPostMarkdown = errors.New("invalid post Markdown")
	// ErrPostTitle identifies an invalid title or a missing required long-post title.
	ErrPostTitle = errors.New("invalid post title")
)

// PostTranslation holds the text of a post in one exact locale.
type PostTranslation struct {
	code     locale.Code
	title    string
	markdown string
	kind     PostKind
}

// NewPostTranslation checks text bounds and derives kind from the supplied Markdown.
func NewPostTranslation(code locale.Code, title, markdown string) (PostTranslation, error) {
	_, err := locale.Parse(string(code))
	if err != nil {
		return PostTranslation{}, ErrPostTranslationLocale
	}

	if !validPostgresText(markdown) {
		return PostTranslation{}, ErrPostMarkdown
	}

	length := utf8.RuneCountInString(markdown)
	if length < minPostMarkdownScalars || length > maxPostMarkdownScalars {
		return PostTranslation{}, ErrPostMarkdown
	}

	kind := kindFromLength(length)
	if !validPostgresText(title) || utf8.RuneCountInString(title) > maxPostTitleScalars ||
		(kind == KindLong && strings.TrimSpace(title) == "") {
		return PostTranslation{}, ErrPostTitle
	}

	return PostTranslation{code: code, title: title, markdown: markdown, kind: kind}, nil
}

// Locale returns the exact locale of the translation.
func (post PostTranslation) Locale() locale.Code { return post.code }

// Title returns the original title, which may be empty for a short post.
func (post PostTranslation) Title() string { return post.title }

// Markdown returns the validated text without normalization or trimming.
func (post PostTranslation) Markdown() string { return post.markdown }

// Kind returns the numeric classification derived from the Markdown.
func (post PostTranslation) Kind() PostKind { return post.kind }
