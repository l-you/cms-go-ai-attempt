package load

import (
	"context"
	"errors"
	"time"
)

const memorySampleInterval = 100 * time.Millisecond

// MemorySampling retains maxima across regular kernel reads without storing a time series.
type MemorySampling struct {
	Count   uint64        `json:"count"`
	Maximum ProcessMemory `json:"maximum"`
}

// SampleProcessMemory reads the initial counters and then samples until cancellation.
// Cancellation stops observation normally; a missing process or counter remains an error.
func SampleProcessMemory(ctx context.Context, processID int) (MemorySampling, error) {
	var samples MemorySampling

	if ctx == nil || processID <= 0 {
		return samples, errProcessMemory
	}

	ticker := time.NewTicker(memorySampleInterval)
	defer ticker.Stop()

	for {
		memory, err := readProcessMemory(processID)
		if err != nil {
			return samples, err
		}

		samples.Count++
		samples.Maximum.PeakBytes = max(samples.Maximum.PeakBytes, memory.PeakBytes)
		samples.Maximum.RSSBytes = max(samples.Maximum.RSSBytes, memory.RSSBytes)

		select {
		case <-ctx.Done():
			return samples, nil
		case <-ticker.C:
		}
	}
}

type samplingResult struct {
	samples MemorySampling
	err     error
}

func startMemorySampling(parent context.Context, processID int) func(*Report, error) error {
	ctx, cancel := context.WithCancel(parent)
	finished := make(chan samplingResult, 1)

	go func() {
		samples, err := SampleProcessMemory(ctx, processID)
		finished <- samplingResult{samples: samples, err: err}
	}()

	return func(report *Report, runErr error) error {
		cancel()

		result := <-finished
		report.Sampling = result.samples
		report.UpdateMaximumObserved()

		peakErr := ValidateAPIPeak(result.samples.Maximum)
		combined := errors.Join(runErr, result.err, peakErr)
		report.Passed = combined == nil

		return combined
	}
}
