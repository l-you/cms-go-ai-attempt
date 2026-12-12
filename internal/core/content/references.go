package content

import (
	"errors"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ReferenceKind identifies the storage target for a canonical Markdown link.
type ReferenceKind uint8

const (
	// InternalPostReference identifies another post.
	InternalPostReference ReferenceKind = 1
	// ExternalLinkReference identifies a CMS-managed external destination.
	ExternalLinkReference ReferenceKind = 2
)

// Reference is one occurrence, in Markdown document order.
type Reference struct {
	Kind   ReferenceKind
	Target identifier.ID
}

// ErrMarkdownReference indicates a malformed reserved Markdown destination.
var ErrMarkdownReference = errors.New("invalid Markdown reference")

// MarkdownReferenceError identifies the zero-based link position without exposing the URL.
type MarkdownReferenceError struct {
	LinkIndex int
}

func (failure MarkdownReferenceError) Error() string { return ErrMarkdownReference.Error() }

func (failure MarkdownReferenceError) Unwrap() error { return ErrMarkdownReference }

// ParseReference validates a reserved destination and ignores ordinary links.
// The original destination and its interpreted spelling must agree for reserved links.
func ParseReference(raw, interpreted string) (Reference, bool, error) {
	var absent Reference

	scheme, _, found := strings.Cut(interpreted, ":")
	if !found {
		return absent, false, nil
	}

	var kind ReferenceKind

	switch strings.ToLower(scheme) {
	case "micro_post":
		kind = InternalPostReference
	case "external_link":
		kind = ExternalLinkReference
	default:
		return absent, false, nil
	}

	if raw != interpreted {
		return Reference{}, false, ErrMarkdownReference
	}

	target, valid := strings.CutPrefix(raw, strings.ToLower(scheme)+"://")
	if !valid {
		return Reference{}, false, ErrMarkdownReference
	}

	id, err := identifier.Parse(target)
	if err != nil || !id.IsV7() || id.String() != target {
		return Reference{}, false, ErrMarkdownReference
	}

	return Reference{Kind: kind, Target: id}, true, nil
}
