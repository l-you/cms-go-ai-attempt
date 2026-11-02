package jobs

import "errors"

// State is the stable PostgreSQL smallint durable job lifecycle.
type State int16

const (
	// Queued waits for its next eligible claim.
	Queued State = 1
	// Running records a claimed attempt whose ownership is determined by its lease.
	Running State = 2
	// Succeeded records a completed effect.
	Succeeded State = 3
	// Failed records a known failed or rejected outcome.
	Failed State = 4
	// Canceled records cancellation before external dispatch.
	Canceled State = 5
	// OutcomeUnknown requires explicit owner resolution before any external replay.
	OutcomeUnknown State = 6
)

var errState = errors.New("unknown job state")

// ParseState rejects zero and unknown persisted states.
func ParseState(value int16) (State, error) {
	state := State(value)
	if !state.Valid() {
		return 0, errState
	}

	return state, nil
}

// Valid reports membership in the approved lifecycle registry.
func (state State) Valid() bool {
	return state >= Queued && state <= OutcomeUnknown
}

// Terminal reports a completed attempt lifecycle, including unresolved external outcome.
func (state State) Terminal() bool {
	return state >= Succeeded && state <= OutcomeUnknown
}

// CanTransition checks lifecycle policy using the current attempt's persisted dispatch fact.
// Lease fences and fresh attempt facts remain application/transaction requirements.
func (state State) CanTransition(next State, dispatched bool) bool {
	switch state {
	case Queued:
		return !dispatched && (next == Running || next == Canceled)
	case Running:
		return runningTransition(next, dispatched)
	case Succeeded, Failed, Canceled, OutcomeUnknown:
		return false
	default:
		return false
	}
}

func runningTransition(next State, dispatched bool) bool {
	switch next {
	case Succeeded, Failed:
		return true
	case Canceled:
		return !dispatched
	case OutcomeUnknown:
		return dispatched
	case Queued, Running:
		return false
	default:
		return false
	}
}
