package load_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestLatencySummary(t *testing.T) {
	t.Parallel()

	values := []time.Duration{100 * time.Millisecond, time.Millisecond, 4 * time.Millisecond, 2 * time.Millisecond}
	result, err := load.SummarizeLatencies(values)
	require.NoError(t, err)
	assert.Equal(t, 4, result.Count)
	assert.Equal(t, time.Millisecond, result.Minimum)
	assert.Equal(t, 2*time.Millisecond, result.P50)
	assert.Equal(t, 100*time.Millisecond, result.P95)
	assert.Equal(t, result.P95, result.P99)
	assert.Equal(t, result.P99, result.Maximum)
	assert.Equal(t, 100*time.Millisecond, values[0], "summary must not mutate samples")
}

func TestLatencyRejectsMissingOrNegative(t *testing.T) {
	t.Parallel()

	_, err := load.SummarizeLatencies(nil)
	require.Error(t, err)
	_, err = load.SummarizeLatencies([]time.Duration{-time.Millisecond})
	require.Error(t, err)
}
