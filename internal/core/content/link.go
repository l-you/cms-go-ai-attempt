package content

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

var (
	errExternalLinkTarget = errors.New("invalid external link target")
	errExternalLinkTitle  = errors.New("invalid external link title")
)

// ExternalLinkTarget is a normalized HTTPS URI with an ASCII DNS or IP host.
type ExternalLinkTarget struct{ value string }

// NewExternalLinkTarget normalizes a URI; the application maps IRI hosts through IDNA first.
func NewExternalLinkTarget(raw string) (ExternalLinkTarget, error) {
	if !validPostgresText(raw) || strings.ContainsFunc(raw, invalidExternalLinkRune) {
		return ExternalLinkTarget{}, errExternalLinkTarget
	}

	parsed, err := url.Parse(raw)
	if err != nil || !validExternalLinkURL(parsed) {
		return ExternalLinkTarget{}, errExternalLinkTarget
	}

	host, valid := canonicalExternalLinkHost(parsed)
	if !valid {
		return ExternalLinkTarget{}, errExternalLinkTarget
	}

	parsed.Scheme = "https"
	parsed.Host = host

	if !normalizeExternalLinkParts(parsed) {
		return ExternalLinkTarget{}, errExternalLinkTarget
	}

	parsed = parsed.ResolveReference(parsed)
	canonical := parsed.String()

	if parsed.Fragment == "" && strings.ContainsRune(raw, '#') {
		canonical += "#"
	}

	return ExternalLinkTarget{value: canonical}, nil
}

// String returns the stable normalized URI used for uniqueness.
func (target ExternalLinkTarget) String() string { return target.value }

func validExternalLinkURL(parsed *url.URL) bool {
	return strings.EqualFold(parsed.Scheme, "https") && parsed.Opaque == "" &&
		parsed.User == nil && parsed.Host != ""
}

func invalidExternalLinkRune(character rune) bool {
	return unicode.IsSpace(character) || unicode.IsControl(character) || character == '\\'
}

func normalizeExternalLinkParts(parsed *url.URL) bool {
	path, valid := canonicalExternalLinkComponent(parsed.EscapedPath())
	if !valid {
		return false
	}

	if path == "" {
		path = "/"
	}

	decoded, err := url.PathUnescape(path)
	if err != nil {
		return false
	}

	parsed.Path, parsed.RawPath = decoded, path

	query, valid := canonicalExternalLinkComponent(parsed.RawQuery)
	if !valid {
		return false
	}

	fragment, valid := canonicalExternalLinkComponent(parsed.EscapedFragment())
	if !valid {
		return false
	}

	decoded, err = url.PathUnescape(fragment)
	if err != nil {
		return false
	}

	parsed.RawQuery, parsed.Fragment, parsed.RawFragment = query, decoded, fragment

	return true
}

// ExternalLinkTranslation holds one required exact-locale display title.
type ExternalLinkTranslation struct {
	code  locale.Code
	title string
}

// NewExternalLinkTranslation validates stored text without silently trimming it.
func NewExternalLinkTranslation(code locale.Code, title string) (ExternalLinkTranslation, error) {
	_, err := locale.Parse(string(code))
	if err != nil {
		return ExternalLinkTranslation{}, fmt.Errorf("external link locale: %w", err)
	}

	if !validPostgresText(title) || strings.TrimSpace(title) == "" {
		return ExternalLinkTranslation{}, errExternalLinkTitle
	}

	return ExternalLinkTranslation{code: code, title: title}, nil
}

// Locale returns the exact locale of the title.
func (text ExternalLinkTranslation) Locale() locale.Code { return text.code }

// Title preserves the valid input title exactly.
func (text ExternalLinkTranslation) Title() string { return text.title }
