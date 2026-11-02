package jobs

import "errors"

// FailureClass is the stable smallint diagnostic classification.
type FailureClass int16

// LeaseExpired identifies ownership expiry; dispatch state determines whether its effect is known.
const LeaseExpired FailureClass = 1

var errFailureClass = errors.New("unknown job failure class")

// Valid reports the currently supported failure classification.
func (class FailureClass) Valid() bool { return class == LeaseExpired }

// ParseFailureClass rejects unknown storage values without a fallback classification.
func ParseFailureClass(value int16) (FailureClass, error) {
	class := FailureClass(value)
	if !class.Valid() {
		return 0, errFailureClass
	}

	return class, nil
}
