package application

import "errors"

var (
	// ErrUnauthenticated covers missing, invalid, expired and locally disabled identities.
	ErrUnauthenticated = errors.New("authentication required")
	// ErrForbidden denies a capability without exposing identity details.
	ErrForbidden = errors.New("permission denied")
	// ErrAuthenticationUnavailable denotes a fail-closed infrastructure failure.
	ErrAuthenticationUnavailable = errors.New("authentication unavailable")
	// ErrAuthenticationFault hides unexpected worker panics without retaining their values.
	ErrAuthenticationFault = errors.New("authentication failed internally")
	errAuthConfiguration   = errors.New("invalid authentication configuration")
)

type authenticationError struct {
	cause error
}

// AuthenticationUnavailable retains internal cancellation/error classification while redacting formatting.
func AuthenticationUnavailable(cause error) error {
	return authenticationError{cause: cause}
}

func (authenticationError) Error() string { return ErrAuthenticationUnavailable.Error() }

func (authenticationError) GoString() string { return ErrAuthenticationUnavailable.Error() }

func (authenticationError) Is(target error) bool { return target == ErrAuthenticationUnavailable }

func (failure authenticationError) Unwrap() error { return failure.cause }
