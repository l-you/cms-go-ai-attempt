package load_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestProcessSamplingReadsRealKernelUntilCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 250*time.Millisecond)
	defer cancel()

	samples, err := load.SampleProcessMemory(ctx, os.Getpid())
	require.NoError(t, err)
	require.Positive(t, samples.Count)
	require.Positive(t, samples.Maximum.RSSBytes)
	require.GreaterOrEqual(t, samples.Maximum.PeakBytes, samples.Maximum.RSSBytes)
	require.ErrorIs(t, ctx.Err(), context.DeadlineExceeded)
}

func TestProcessSamplingCapturesInitialMemoryWhenAlreadyCanceled(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	samples, err := load.SampleProcessMemory(ctx, os.Getpid())
	require.NoError(t, err)
	require.EqualValues(t, 1, samples.Count)
	require.Positive(t, samples.Maximum.PeakBytes)
}

func TestProcessSamplingRejectsMissingProcess(t *testing.T) {
	t.Parallel()

	samples, err := load.SampleProcessMemory(t.Context(), -1)
	require.Error(t, err)
	require.Zero(t, samples.Count)
	require.Zero(t, samples.Maximum)
}

func TestProcessSamplingReportsMissingKernelCounters(t *testing.T) {
	t.Parallel()

	const missingProcessID = 1<<31 - 1

	samples, err := load.SampleProcessMemory(t.Context(), missingProcessID)
	require.ErrorIs(t, err, os.ErrNotExist)
	require.Zero(t, samples.Count)
	require.Zero(t, samples.Maximum)
}
