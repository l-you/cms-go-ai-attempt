package application_test

import (
	"context"
	"fmt"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthScopeIndependentWaiterDeadlines(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		operation, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()

		fixture := newAuthFixture(t, identity.Editor, true)
		fixture.verifyHook = func(ctx context.Context) error {
			select {
			case <-time.After(50 * time.Millisecond):
				return nil
			case <-ctx.Done():
				return fmt.Errorf("fixture canceled: %w", ctx.Err())
			}
		}
		scope := fixtureScope(operation, t, fixture)

		short, cancelShort := context.WithTimeout(operation, 10*time.Millisecond)
		defer cancelShort()

		shortResult := make(chan error, 1)
		sharedResult := make(chan error, 1)

		go func() { _, err := scope.Require(short, identity.ReadDrafts); shortResult <- err }()
		go func() { _, err := scope.Require(operation, identity.ReadDrafts); sharedResult <- err }()

		require.ErrorIs(t, <-shortResult, context.DeadlineExceeded)
		require.NoError(t, <-sharedResult)
		assert.EqualValues(t, 1, fixture.sessionCalls.Load())
		assert.EqualValues(t, 1, fixture.storeCalls.Load())
	})
}

func TestAuthScopeOperationCancelsSharedWork(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		operation, cancelOperation := context.WithTimeout(t.Context(), time.Second)
		defer cancelOperation()

		started := make(chan struct{})
		finished := make(chan struct{})
		fixture := newAuthFixture(t, identity.Editor, true)
		fixture.verifyHook = func(ctx context.Context) error {
			close(started)
			<-ctx.Done()
			close(finished)

			return fmt.Errorf("fixture canceled: %w", ctx.Err())
		}
		scope := fixtureScope(operation, t, fixture)
		caller, cancelCaller := context.WithCancel(operation)
		result := make(chan error, 1)

		go func() { _, err := scope.Require(caller, identity.ReadDrafts); result <- err }()

		<-started
		cancelCaller()
		require.ErrorIs(t, <-result, context.Canceled)
		synctest.Wait()

		select {
		case <-finished:
			t.Fatal("an individual waiter must not cancel authentication shared by the operation")
		default:
		}

		cancelOperation()
		<-finished

		_, err := scope.Require(operation, identity.ReadDrafts)
		require.ErrorIs(t, err, context.Canceled)
		assert.Zero(t, fixture.storeCalls.Load())
	})
}

func TestAuthScopeCanceledCacheHitIsRejected(t *testing.T) {
	t.Parallel()

	operation, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	fixture := newAuthFixture(t, identity.Owner, true)
	scope := fixtureScope(operation, t, fixture)
	_, err := scope.Require(operation, identity.ManageUsers)
	require.NoError(t, err)

	caller, cancelCaller := context.WithCancel(operation)
	cancelCaller()

	_, err = scope.Require(caller, identity.ManageUsers)
	require.ErrorIs(t, err, context.Canceled)
	assert.EqualValues(t, 1, fixture.sessionCalls.Load())
}
