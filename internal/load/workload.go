package load

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	probeConcurrency   = 20
	probeRate          = 100
	probeWaveInterval  = time.Second * probeConcurrency / probeRate
	probeResponseLimit = 64 * 1024
)

var errWorkload = errors.New("probe workload failed response or completion deadline")

// Workload reports every scheduled request and actual completion timing.
type Workload struct {
	Requests          int            `json:"requests"`
	Successful        int            `json:"successful"`
	Failures          int            `json:"failures"`
	CompletedInWindow int            `json:"completedInWindow"`
	MaximumConcurrent int32          `json:"maximumConcurrent"`
	WindowSeconds     int            `json:"windowSeconds"`
	ElapsedNS         time.Duration  `json:"elapsedNs"`
	AchievedPerSecond float64        `json:"achievedPerSecond"`
	Latency           LatencySummary `json:"latency"`
}

type probeSample struct {
	latency   time.Duration
	completed time.Time
	err       error
}

type waveState struct {
	active  atomic.Int32
	maximum atomic.Int32
}

type workloadPlan struct {
	request  func(int) Request
	validate func(Request, int, []byte) error
}

// RunWorkload uses real HTTP with waves of twenty every 200 ms; durations are whole seconds.
func RunWorkload(ctx context.Context, client *http.Client, address string, seconds int) (Workload, error) {
	return runWorkload(ctx, client, address, seconds, workloadPlan{request: ProbeRequest, validate: ValidateResponse})
}

func runWorkload(
	ctx context.Context, client *http.Client, address string, seconds int, plan workloadPlan,
) (Workload, error) {
	if seconds < 1 || seconds > measurementSeconds {
		return Workload{}, errWorkload
	}

	err := ctx.Err()
	if err != nil {
		return Workload{}, fmt.Errorf("begin workload: %w", err)
	}

	start := time.Now()
	boundary := start.Add(time.Duration(seconds) * time.Second)
	samples := make([]probeSample, seconds*probeRate)

	var state waveState

	for offset := 0; offset < len(samples); offset += probeConcurrency {
		err := waitUntil(ctx, start.Add(time.Duration(offset/probeConcurrency)*probeWaveInterval))
		if err != nil {
			return Workload{}, err
		}

		runWave(ctx, client, address, samples[offset:offset+probeConcurrency], offset, &state, plan)
	}

	err = waitUntil(ctx, boundary)
	if err != nil {
		return Workload{}, err
	}

	return summarizeWorkload(samples, seconds, time.Since(start), boundary, state.maximum.Load())
}

func runWave(ctx context.Context, client *http.Client, address string, samples []probeSample,
	offset int, state *waveState, plan workloadPlan,
) {
	var workers sync.WaitGroup

	for index := range samples {
		workers.Go(func() {
			current := state.active.Add(1)
			defer state.active.Add(-1)

			for previous := state.maximum.Load(); current > previous; previous = state.maximum.Load() {
				if state.maximum.CompareAndSwap(previous, current) {
					break
				}
			}

			started := time.Now()
			err := performPlannedProbe(ctx, client, address, plan.request(offset+index), plan.validate)
			samples[index] = probeSample{latency: time.Since(started), completed: time.Now(), err: err}
		})
	}

	workers.Wait()
}

func performProbe(ctx context.Context, client *http.Client, address string, probe Request) error {
	return performPlannedProbe(ctx, client, address, probe, ValidateResponse)
}

func performPlannedProbe(ctx context.Context, client *http.Client, address string, probe Request,
	validate func(Request, int, []byte) error,
) error {
	request, err := http.NewRequestWithContext(ctx, probe.Method, address+probe.Path, strings.NewReader(probe.Body))
	if err != nil {
		return fmt.Errorf("create probe request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("perform probe request: %w", err)
	}

	body, readErr := io.ReadAll(io.LimitReader(response.Body, probeResponseLimit+1))

	closeErr := response.Body.Close()
	if readErr != nil || closeErr != nil {
		return fmt.Errorf("read probe response: %w", errors.Join(readErr, closeErr))
	}

	if len(body) > probeResponseLimit {
		return errWorkload
	}

	return validate(probe, response.StatusCode, body)
}

func waitUntil(ctx context.Context, deadline time.Time) error {
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("wait for probe schedule: %w", ctx.Err())
	}
}

func summarizeWorkload(samples []probeSample, seconds int, elapsed time.Duration,
	boundary time.Time, maximum int32,
) (Workload, error) {
	var result Workload

	latencies := make([]time.Duration, 0, len(samples))
	for _, sample := range samples {
		latencies = append(latencies, sample.latency)

		if sample.err != nil {
			result.Failures++
		} else {
			result.Successful++
		}

		if !sample.completed.After(boundary) {
			result.CompletedInWindow++
		}
	}

	summary, err := SummarizeLatencies(latencies)
	if err != nil {
		return Workload{}, err
	}

	result.Requests, result.WindowSeconds, result.ElapsedNS = len(samples), seconds, elapsed
	result.MaximumConcurrent, result.Latency = maximum, summary

	result.AchievedPerSecond = float64(result.CompletedInWindow) / elapsed.Seconds()

	if result.Failures != 0 || result.CompletedInWindow != result.Requests {
		return result, errWorkload
	}

	return result, nil
}
