// Package locale defines the approved semantic locale codes independent of storage and transport.
package locale

// Code is a semantic language-region identifier, not an arbitrary language string.
type Code string

// Approved codes match the legacy CMS registry; public website short paths are a separate mapping.
const (
	English   Code = "en-US"
	Ukrainian Code = "uk-UA"
	German    Code = "de-DE"
	Hindi     Code = "hi-IN"
	Japanese  Code = "ja-JP"
	Russian   Code = "ru-RU"
	French    Code = "fr-FR"
	Spanish   Code = "es-ES"
)

// Locale contains registry metadata used by application queries.
type Locale struct {
	Code        Code
	Enabled     bool
	IsDefault   bool
	DisplayName string
}

type unknownCodeError struct{}

func (unknownCodeError) Error() string { return "unsupported locale code" }

// Parse rejects unknown codes and never silently normalizes or falls back to another language.
func Parse(text string) (Code, error) {
	code := Code(text)

	switch code {
	case English, Ukrainian, German, Hindi, Japanese, Russian, French, Spanish:
		return code, nil
	default:
		return "", unknownCodeError{}
	}
}
