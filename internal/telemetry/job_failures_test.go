package telemetry_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
	"github.com/RevoTale/cms-go/internal/telemetry"
	"github.com/stretchr/testify/assert"
)

var (
	errPrivateBody     = errors.New("private-provider-body")
	errPrivatePassword = errors.New("private-password")
)

func TestJobFailuresCountsAndDiscardsDiagnostics(t *testing.T) {
	t.Parallel()

	var (
		counts telemetry.JobFailures
		output bytes.Buffer
	)

	logger := slog.New(slog.NewJSONHandler(&output, nil))

	counts.ReportFailure(jobs.ProvisionIdentity, application.PollClaim, errPrivateBody)
	counts.ReportFailure(jobs.DeactivateIdentity, application.PollExecution, errPrivatePassword)
	counts.ReportFailure(jobs.Kind(255), application.PollExecution, nil)
	counts.ReportFailure(jobs.ProvisionIdentity, application.JobPollPhase(255), nil)
	counts.Flush(t.Context(), logger)

	first := output.String()
	assert.Contains(t, first, `"kind":9,"phase":2,"count":1`)
	assert.Contains(t, first, `"kind":10,"phase":3,"count":1`)
	assert.NotContains(t, first, "private")
	counts.Flush(t.Context(), logger)
	assert.Equal(t, first, output.String())
}

func TestJobFailuresConcurrentRecording(t *testing.T) {
	t.Parallel()

	var (
		counts  telemetry.JobFailures
		writers sync.WaitGroup
	)

	for range 20 {
		writers.Go(func() {
			for range 100 {
				counts.ReportFailure(jobs.ProvisionIdentity, application.PollQuarantine, nil)
			}
		})
	}

	writers.Wait()

	var output bytes.Buffer

	counts.Flush(context.Background(), slog.New(slog.NewJSONHandler(&output, nil)))
	assert.Equal(t, 1, strings.Count(output.String(), "worker.poll_failures"))
	assert.Contains(t, output.String(), `"count":2000`)
}
