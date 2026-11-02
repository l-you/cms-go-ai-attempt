package jobs

import "errors"

// FailureClass is the stable smallint diagnostic classification.
type FailureClass int16

const (
	// LeaseExpired identifies ownership expiry; dispatch determines whether its effect is known.
	LeaseExpired FailureClass = 1
	// KnownFailure means no effect completed or a verified result was rejected.
	KnownFailure FailureClass = 2
	// UncertainEffect means a dispatched effect has no provable accepted outcome.
	UncertainEffect FailureClass = 3
	// RetryableNoEffect closes an attempt before a separately fenced future claim.
	RetryableNoEffect FailureClass = 4
)

var errFailureClass = errors.New("unknown job failure class")

// Valid reports membership in the implemented failure registry.
func (class FailureClass) Valid() bool { return class >= LeaseExpired && class <= RetryableNoEffect }

// ActiveOutcome maps only explicit active-owner failures; expiry has its own reconciliation fence.
func (class FailureClass) ActiveOutcome() (State, bool) {
	switch class {
	case KnownFailure:
		return Failed, true
	case UncertainEffect:
		return OutcomeUnknown, true
	case LeaseExpired, RetryableNoEffect:
		return 0, false
	default:
		return 0, false
	}
}

// ParseFailureClass rejects unknown storage values without a fallback classification.
func ParseFailureClass(value int16) (FailureClass, error) {
	class := FailureClass(value)
	if !class.Valid() {
		return 0, errFailureClass
	}

	return class, nil
}
