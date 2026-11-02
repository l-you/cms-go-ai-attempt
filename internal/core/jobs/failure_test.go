package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobFailureClassIsClosed(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		value int16
		class jobs.FailureClass
	}{{1, jobs.LeaseExpired}, {2, jobs.KnownFailure}, {3, jobs.UncertainEffect}, {4, jobs.RetryableNoEffect}} {
		class, err := jobs.ParseFailureClass(test.value)
		require.NoError(t, err)
		assert.Equal(t, test.class, class)
		assert.True(t, class.Valid())
	}

	for _, value := range []int16{-32768, -1, 0, 5, 32767} {
		assert.False(t, jobs.FailureClass(value).Valid())
		class, err := jobs.ParseFailureClass(value)
		require.Error(t, err)
		assert.Zero(t, class)
	}
}

func TestJobActiveFailureOutcomeIsExplicit(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		class   jobs.FailureClass
		state   jobs.State
		allowed bool
	}{
		{jobs.KnownFailure, jobs.Failed, true},
		{jobs.UncertainEffect, jobs.OutcomeUnknown, true},
		{jobs.LeaseExpired, 0, false},
		{jobs.RetryableNoEffect, 0, false},
		{0, 0, false},
		{32767, 0, false},
	} {
		state, allowed := test.class.ActiveOutcome()
		assert.Equal(t, test.state, state)
		assert.Equal(t, test.allowed, allowed)
	}
}
