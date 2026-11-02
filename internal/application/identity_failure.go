package application

import (
	"errors"
	"time"
)

// IdentityFailureKind is provider response evidence, not permission to retry an external effect.
type IdentityFailureKind int16

const (
	// IdentityRejected is a complete ordinary provider rejection.
	IdentityRejected IdentityFailureKind = 1
	// IdentityRetryable is a complete rate-limited response, subject to hint and durable retry policy.
	IdentityRetryable IdentityFailureKind = 2
	// IdentityUncertain provides no verified accepted result or no-effect proof.
	IdentityUncertain IdentityFailureKind = 3
)

var errIdentityFailureEvidence = errors.New("invalid identity failure evidence")

// Valid rejects unknown closed evidence kinds.
func (kind IdentityFailureKind) Valid() bool {
	return kind >= IdentityRejected && kind <= IdentityUncertain
}

// IdentityFailureEvidence carries bounded primitive facts only, never raw body or header text.
type IdentityFailureEvidence struct {
	Kind         IdentityFailureKind
	RetryAfter   time.Duration
	RetryAllowed bool
}

// Valid checks that retry hints cannot authorize a different outcome category.
func (evidence IdentityFailureEvidence) Valid() bool {
	if !evidence.Kind.Valid() || evidence.RetryAfter < 0 {
		return false
	}

	if evidence.Kind == IdentityRetryable {
		return evidence.RetryAllowed || evidence.RetryAfter == 0
	}

	return !evidence.RetryAllowed && evidence.RetryAfter == 0
}

// IdentityFailureError retains typed facts and private cause with stable redacted formatting.
type IdentityFailureError struct {
	evidence IdentityFailureEvidence
	cause    error
}

// NewIdentityFailureError validates and copies facts before they cross a provider boundary.
func NewIdentityFailureError(evidence IdentityFailureEvidence, cause error) (IdentityFailureError, error) {
	if !evidence.Valid() {
		return IdentityFailureError{}, errIdentityFailureEvidence
	}

	return IdentityFailureError{evidence: evidence, cause: cause}, nil
}

// Error never exposes provider diagnostics.
func (IdentityFailureError) Error() string { return ErrIdentityAdministrationUnavailable.Error() }

// GoString preserves redaction in Go-syntax formatting.
func (failure IdentityFailureError) GoString() string { return failure.Error() }

// Unwrap preserves explicitly requested cause classification.
func (failure IdentityFailureError) Unwrap() error { return failure.cause }

// Evidence returns validated copied facts; a zero value grants no classification.
func (failure IdentityFailureError) Evidence() (IdentityFailureEvidence, bool) {
	return failure.evidence, failure.evidence.Valid()
}

// identityFailureEvidence seals decisive response authority to this application error type.
func (failure IdentityFailureError) identityFailureEvidence() (IdentityFailureEvidence, bool) {
	return failure.Evidence()
}
