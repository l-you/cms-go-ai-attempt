package load

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"time"
)

const (
	warmupSeconds      = 10
	measurementSeconds = 60
	apiPeakLimit       = 16 * 1024 * 1024
	requestTimeout     = 20 * time.Second
)

var errPeak = errors.New("API VmHWM exceeds 16 MiB")

// Report records the current read-only feasibility subset, never final CMS acceptance.
type Report struct {
	Scope           string         `json:"scope"`
	GoVersion       string         `json:"goVersion"`
	Architecture    string         `json:"architecture"`
	StartedUTC      time.Time      `json:"startedUtc"`
	TargetRate      int            `json:"targetRate"`
	Concurrency     int            `json:"concurrency"`
	PeakLimitBytes  uint64         `json:"peakLimitBytes"`
	MaximumObserved ProcessMemory  `json:"maximumObserved"`
	Baseline        Observation    `json:"baseline"`
	Warm            Observation    `json:"warm"`
	Final           Observation    `json:"final"`
	Sampling        MemorySampling `json:"sampling"`
	Warmup          Workload       `json:"warmup"`
	Measurement     Workload       `json:"measurement"`
	Passed          bool           `json:"passed"`
}

// RunProbe owns one real API child; the load generator is outside its memory accounting.
func RunProbe(ctx context.Context, databaseURL string) (Report, error) {
	var report Report

	err := ValidateLocalDatabase(databaseURL)
	if err != nil {
		return report, err
	}

	api, err := startAPI(ctx, databaseURL)
	if err != nil {
		return report, err
	}

	report, runErr := api.measure(ctx)

	stopErr := api.stop()
	if runErr != nil || stopErr != nil {
		report.Passed = false
	}

	return report, errors.Join(runErr, stopErr)
}

type measurementPlan struct {
	scope    string
	client   *http.Client
	workload func(context.Context, *http.Client, string, int) (Workload, error)
}

func (api *ownedAPI) measure(ctx context.Context) (Report, error) {
	var client http.Client

	client.Timeout = requestTimeout
	defer client.CloseIdleConnections()

	return api.measureWith(ctx, measurementPlan{
		scope:  "P02 read-only feasibility: 25% live, 25% ready, 50% publicLocales; final CMS mix pending",
		client: &client, workload: RunWorkload,
	})
}

func (api *ownedAPI) measureWith(ctx context.Context, plan measurementPlan) (Report, error) {
	finishSampling := startMemorySampling(ctx, api.command.Process.Pid)
	report, err := api.measureStages(ctx, plan)

	err = finishSampling(&report, err)

	return report, err
}

func (api *ownedAPI) measureStages(ctx context.Context, plan measurementPlan) (Report, error) {
	var report Report

	report = Report{
		Scope:     plan.scope,
		GoVersion: runtime.Version(), Architecture: runtime.GOARCH, StartedUTC: time.Now().UTC(),
		TargetRate: probeRate, Concurrency: probeConcurrency, PeakLimitBytes: apiPeakLimit,
		Baseline: report.Baseline, Warm: report.Warm, Final: report.Final,
		Warmup: report.Warmup, Measurement: report.Measurement, Sampling: report.Sampling, Passed: false,
		MaximumObserved: report.MaximumObserved,
	}

	err := api.ready(ctx, plan.client)
	if err != nil {
		return report, err
	}

	report.Baseline, err = observeProcess(ctx, api.command.Process, api.events)
	if err != nil {
		return report, err
	}

	report.Warmup, err = plan.workload(ctx, plan.client, api.address, warmupSeconds)
	if err != nil {
		return report, err
	}

	report.Warm, err = observeProcess(ctx, api.command.Process, api.events)
	if err != nil {
		return report, err
	}

	report.Measurement, err = plan.workload(ctx, plan.client, api.address, measurementSeconds)

	var observationErr error

	report.Final, observationErr = observeProcess(ctx, api.command.Process, api.events)
	if err != nil || observationErr != nil {
		return report, fmt.Errorf("measure API: %w", errors.Join(err, observationErr))
	}

	err = ValidateAPIPeak(report.Baseline.Kernel, report.Warm.Kernel, report.Final.Kernel)
	if err != nil {
		return report, err
	}

	report.Passed = true

	return report, nil
}
