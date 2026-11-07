package application

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/RevoTale/cms-go/internal/core/content"
)

// ErrInvalidExternalLinkTarget rejects malformed input without retaining its possibly sensitive URI.
var ErrInvalidExternalLinkTarget = errors.New("invalid external link target")

// ExternalLinkHostMapper maps one host to validated ASCII without provider diagnostics.
type ExternalLinkHostMapper func(string) (string, bool)

// NormalizeExternalLinkTarget maps an IRI DNS host before core URI validation and normalization.
func NormalizeExternalLinkTarget(raw string, mapHost ExternalLinkHostMapper) (content.ExternalLinkTarget, error) {
	if mapHost == nil || !utf8.ValidString(raw) {
		return content.ExternalLinkTarget{}, ErrInvalidExternalLinkTarget
	}

	parsed, err := url.Parse(raw)
	if err != nil || !validExternalLinkIRI(parsed) {
		return content.ExternalLinkTarget{}, ErrInvalidExternalLinkTarget
	}

	host, valid := externalLinkIRIHost(parsed, mapHost)
	if !valid {
		return content.ExternalLinkTarget{}, ErrInvalidExternalLinkTarget
	}

	delimiter := strings.Index(raw, "://")
	if delimiter < 0 {
		return content.ExternalLinkTarget{}, ErrInvalidExternalLinkTarget
	}

	const authoritySeparatorBytes = 3

	start := delimiter + authoritySeparatorBytes
	end := len(raw)

	if relative := strings.IndexAny(raw[start:], "/?#"); relative >= 0 {
		end = start + relative
	}

	// Replace only the authority: URL.String would conceal invalid raw spaces and lose an empty fragment.
	target, err := content.NewExternalLinkTarget(raw[:start] + host + raw[end:])
	if err != nil {
		return content.ExternalLinkTarget{}, ErrInvalidExternalLinkTarget
	}

	return target, nil
}

func externalLinkIRIHost(parsed *url.URL, mapHost ExternalLinkHostMapper) (string, bool) {
	_, err := netip.ParseAddr(parsed.Hostname())
	if err == nil {
		return parsed.Host, true
	}

	ascii, valid := mapHost(parsed.Hostname())
	if !valid {
		return "", false
	}

	if port := parsed.Port(); port != "" {
		return net.JoinHostPort(ascii, port), true
	}

	return ascii, true
}

func validExternalLinkIRI(parsed *url.URL) bool {
	return parsed.User == nil && parsed.Opaque == "" && parsed.Host != ""
}
