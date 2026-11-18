package media

import (
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	// MaxAltBytes bounds required alternative text.
	MaxAltBytes = 1024
	// MaxDescriptionBytes bounds optional multiline text.
	MaxDescriptionBytes = 16 << 10
	// MaxCaptionBytes bounds optional caption text.
	MaxCaptionBytes = 4 << 10
)

var (
	// ErrMediaAlt identifies invalid or blank alternative text.
	ErrMediaAlt = errors.New("invalid media alternative text")
	// ErrMediaDescription identifies invalid optional media description.
	ErrMediaDescription = errors.New("invalid media description")
	// ErrMediaCaption identifies invalid optional media caption.
	ErrMediaCaption = errors.New("invalid media caption")
)

// LocalizedText is editable media metadata for one locale.
type LocalizedText struct {
	alt            string
	description    string
	caption        string
	hasDescription bool
	hasCaption     bool
}

// NewLocalizedText preserves exact UTF-8 and distinguishes empty text from absence.
func NewLocalizedText(alt string, description, caption *string) (LocalizedText, error) {
	if !validMediaText(alt, MaxAltBytes) || strings.TrimSpace(alt) == "" {
		return LocalizedText{}, ErrMediaAlt
	}

	text := LocalizedText{alt: alt, description: "", caption: "", hasDescription: false, hasCaption: false}

	if description != nil {
		if !validMediaText(*description, MaxDescriptionBytes) {
			return LocalizedText{}, ErrMediaDescription
		}

		text.description, text.hasDescription = *description, true
	}

	if caption != nil {
		if !validMediaText(*caption, MaxCaptionBytes) {
			return LocalizedText{}, ErrMediaCaption
		}

		text.caption, text.hasCaption = *caption, true
	}

	return text, nil
}

// Alt returns the required text with its original whitespace.
func (text LocalizedText) Alt() string { return text.alt }

// Description returns the optional description and whether one was supplied.
func (text LocalizedText) Description() (string, bool) { return text.description, text.hasDescription }

// Caption returns the optional caption and whether one was supplied.
func (text LocalizedText) Caption() (string, bool) { return text.caption, text.hasCaption }

func validMediaText(value string, maximum int) bool {
	return len(value) <= maximum && utf8.ValidString(value) && !strings.ContainsRune(value, 0)
}
