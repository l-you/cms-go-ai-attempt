package load

import (
	"errors"
	"slices"
	"time"
)

const percentileScale = 100

const (
	medianPercent = 50
	p95Percent    = 95
	p99Percent    = 99
)

var errLatency = errors.New("missing or negative latency samples")

// LatencySummary uses nearest-rank percentiles without modifying the samples.
type LatencySummary struct {
	Count   int           `json:"count"`
	Minimum time.Duration `json:"minimumNs"`
	P50     time.Duration `json:"p50Ns"`
	P95     time.Duration `json:"p95Ns"`
	P99     time.Duration `json:"p99Ns"`
	Maximum time.Duration `json:"maximumNs"`
}

// SummarizeLatencies requires at least one nonnegative measured duration.
func SummarizeLatencies(values []time.Duration) (LatencySummary, error) {
	if len(values) == 0 {
		return LatencySummary{}, errLatency
	}

	for _, value := range values {
		if value < 0 {
			return LatencySummary{}, errLatency
		}
	}

	ordered := slices.Clone(values)
	slices.Sort(ordered)

	return LatencySummary{
		Count: len(ordered), Minimum: ordered[0], Maximum: ordered[len(ordered)-1],
		P50: percentile(ordered, medianPercent), P95: percentile(ordered, p95Percent),
		P99: percentile(ordered, p99Percent),
	}, nil
}

func percentile(ordered []time.Duration, percent int) time.Duration {
	index := (len(ordered)*percent+percentileScale-1)/percentileScale - 1

	return ordered[index]
}
