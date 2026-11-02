package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobStatesHaveStableNumbers(t *testing.T) {
	t.Parallel()

	states := []jobs.State{jobs.Queued, jobs.Running, jobs.Succeeded, jobs.Failed, jobs.Canceled, jobs.OutcomeUnknown}

	for index, state := range states {
		assert.Equal(t, int16(index+1), int16(state))
		assert.True(t, state.Valid())
		assert.Equal(t, index >= 2, state.Terminal())
		parsed, err := jobs.ParseState(int16(index + 1))
		require.NoError(t, err)
		assert.Equal(t, state, parsed)
	}

	for _, value := range []int16{-32768, -1, 0, 7, 32767} {
		assert.False(t, jobs.State(value).Valid())
		assert.False(t, jobs.State(value).Terminal())
		parsed, err := jobs.ParseState(value)
		require.Error(t, err)
		assert.Zero(t, parsed)
	}
}

func TestJobTransitionMatrixRespectsDispatch(t *testing.T) {
	t.Parallel()

	type transition struct {
		from       jobs.State
		to         jobs.State
		dispatched bool
	}

	allowed := map[transition]bool{
		{from: jobs.Queued, to: jobs.Running, dispatched: false}:        true,
		{from: jobs.Queued, to: jobs.Canceled, dispatched: false}:       true,
		{from: jobs.Running, to: jobs.Succeeded, dispatched: false}:     true,
		{from: jobs.Running, to: jobs.Succeeded, dispatched: true}:      true,
		{from: jobs.Running, to: jobs.Failed, dispatched: false}:        true,
		{from: jobs.Running, to: jobs.Failed, dispatched: true}:         true,
		{from: jobs.Running, to: jobs.Canceled, dispatched: false}:      true,
		{from: jobs.Running, to: jobs.OutcomeUnknown, dispatched: true}: true,
	}

	for from := jobs.State(0); from <= jobs.State(7); from++ {
		for to := jobs.State(0); to <= jobs.State(7); to++ {
			for _, dispatched := range []bool{false, true} {
				expected := allowed[transition{from: from, to: to, dispatched: dispatched}]
				assert.Equal(t, expected, from.CanTransition(to, dispatched),
					"from=%d to=%d dispatched=%t", from, to, dispatched)
			}
		}
	}
}
