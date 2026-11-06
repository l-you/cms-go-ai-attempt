package content

import (
	"errors"
	"fmt"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

var (
	errTagIdentifier = errors.New("invalid tag identifier")
	errTagTitle      = errors.New("invalid tag title")
)

// TagIdentifier holds the case-sensitive identifier shared by all locales of a tag.
type TagIdentifier struct{ value string }

// NewTagIdentifier accepts the legacy ASCII word alphabet without normalizing case.
func NewTagIdentifier(value string) (TagIdentifier, error) {
	if value == "" {
		return TagIdentifier{}, errTagIdentifier
	}

	for _, character := range value {
		switch {
		case character >= 'A' && character <= 'Z', character >= 'a' && character <= 'z',
			character >= '0' && character <= '9', character == '_':
		default:
			return TagIdentifier{}, errTagIdentifier
		}
	}

	return TagIdentifier{value: value}, nil
}

// String returns the validated identifier.
func (id TagIdentifier) String() string { return id.value }

// TagTranslation is the required title of a tag in one exact locale.
type TagTranslation struct {
	code  locale.Code
	title string
}

// NewTagTranslation validates a title and preserves its valid input exactly.
func NewTagTranslation(code locale.Code, title string) (TagTranslation, error) {
	_, err := locale.Parse(string(code))
	if err != nil {
		return TagTranslation{}, fmt.Errorf("tag locale: %w", err)
	}

	if !validPostgresText(title) || strings.TrimSpace(title) == "" {
		return TagTranslation{}, errTagTitle
	}

	return TagTranslation{code: code, title: title}, nil
}

// Locale returns the exact locale of the title.
func (translation TagTranslation) Locale() locale.Code { return translation.code }

// Title returns the localized title.
func (translation TagTranslation) Title() string { return translation.title }
