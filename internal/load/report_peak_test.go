package load_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestReportMaximumIncludesFinalProfileWritePeak(t *testing.T) {
	t.Parallel()

	var report load.Report

	report.Sampling.Maximum = load.ProcessMemory{PeakBytes: 20209664, RSSBytes: 20209664}
	report.Final.Kernel = load.ProcessMemory{PeakBytes: 22073344, RSSBytes: 22073344}
	report.UpdateMaximumObserved()
	require.Equal(t, report.Final.Kernel, report.MaximumObserved)
	require.False(t, report.Passed, "counter aggregation cannot certify the workload")
	encoded, err := json.Marshal(report)
	require.NoError(t, err)

	var wire struct {
		Maximum load.ProcessMemory `json:"maximumObserved"`
	}

	require.NoError(t, json.Unmarshal(encoded, &wire))
	require.Equal(t, report.Final.Kernel, wire.Maximum)
}

func TestReportMaximumRetainsEarlierSamplerPeak(t *testing.T) {
	t.Parallel()

	var report load.Report

	report.Sampling.Maximum = load.ProcessMemory{PeakBytes: 19910656, RSSBytes: 19910656}
	report.Final.Kernel = load.ProcessMemory{PeakBytes: 19619840, RSSBytes: 17018880}
	report.UpdateMaximumObserved()
	require.Equal(t, report.Sampling.Maximum, report.MaximumObserved)
}

func TestReportMaximumCountersAreIndependentAndRecomputed(t *testing.T) {
	t.Parallel()

	var report load.Report

	report.Baseline.Kernel = load.ProcessMemory{PeakBytes: 23000000, RSSBytes: 10000000}
	report.Warm.Kernel = load.ProcessMemory{PeakBytes: 22000000, RSSBytes: 21000000}
	report.Passed = true
	report.UpdateMaximumObserved()
	require.Equal(t, load.ProcessMemory{PeakBytes: 23000000, RSSBytes: 21000000}, report.MaximumObserved)
	require.True(t, report.Passed, "aggregation must preserve the actual gate result")
	report.Baseline.Kernel = load.ProcessMemory{PeakBytes: 22000000, RSSBytes: 10000000}
	report.UpdateMaximumObserved()
	require.Equal(t, load.ProcessMemory{PeakBytes: 22000000, RSSBytes: 21000000}, report.MaximumObserved)
}

func TestReportMaximumDoesNotTurnPartialStartupIntoAcceptance(t *testing.T) {
	t.Parallel()

	var report load.Report

	report.UpdateMaximumObserved()
	require.Zero(t, report.MaximumObserved)
	report.Sampling.Maximum = load.ProcessMemory{PeakBytes: 360448, RSSBytes: 360448}
	report.UpdateMaximumObserved()
	require.Equal(t, report.Sampling.Maximum, report.MaximumObserved)
	require.False(t, report.Passed)
}
