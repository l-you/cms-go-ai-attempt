package telemetry

import (
	"context"
	"log/slog"
	"sync/atomic"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const jobFailurePhases = 3

const reportedWorkerKindCount = 4

func reportedWorkerKinds() [reportedWorkerKindCount]jobs.Kind {
	return [reportedWorkerKindCount]jobs.Kind{
		jobs.ProvisionIdentity, jobs.DeactivateIdentity, jobs.PrunePostAutosaves, jobs.VerifyMediaUpload,
	}
}

// JobFailures aggregates known worker kind/phase combinations without retaining causes.
type JobFailures struct {
	counts [reportedWorkerKindCount * jobFailurePhases]atomic.Uint64
}

// ReportFailure records locally without I/O, locks, allocation or retaining private diagnostics.
func (reporter *JobFailures) ReportFailure(kind jobs.Kind, phase application.JobPollPhase, _ error) {
	if phase < application.PollQuarantine || phase > application.PollExecution {
		return
	}

	for index, candidate := range reportedWorkerKinds() {
		if kind == candidate {
			reporter.counts[index*jobFailurePhases+int(phase-application.PollQuarantine)].Add(1)

			return
		}
	}
}

// Flush emits bounded numeric observations outside the polling/execution goroutine.
func (reporter *JobFailures) Flush(ctx context.Context, logger *slog.Logger) {
	for index := range reporter.counts {
		count := reporter.counts[index].Swap(0)
		if count == 0 {
			continue
		}

		logger.WarnContext(ctx, "worker.poll_failures",
			"kind", int(reportedWorkerKinds()[index/jobFailurePhases]),
			"phase", int(application.PollQuarantine)+index%jobFailurePhases, "count", count)
	}
}
