package application

import (
	"context"
	"errors"
	"fmt"
)

var errLocalCommandContext = errors.New("local command requires a bounded context")

type localCommandError struct {
	kind  error
	cause error
}

func (failure localCommandError) Error() string        { return failure.kind.Error() }
func (failure localCommandError) GoString() string     { return failure.kind.Error() }
func (failure localCommandError) Unwrap() error        { return failure.cause }
func (failure localCommandError) Is(target error) bool { return target == failure.kind }

func localCommandFailure(cause, unavailable error, expected ...error) error {
	for _, kind := range expected {
		if errors.Is(cause, kind) {
			return localCommandError{kind: kind, cause: cause}
		}
	}

	return localCommandError{kind: unavailable, cause: cause}
}

func localCommandContext(ctx context.Context) error {
	if ctx == nil {
		return errLocalCommandContext
	}

	if _, bounded := ctx.Deadline(); !bounded {
		return errLocalCommandContext
	}

	cause := ctx.Err()
	if cause != nil {
		return fmt.Errorf("local command context: %w", cause)
	}

	return nil
}
