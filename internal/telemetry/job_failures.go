package telemetry

import (
	"context"
	"log/slog"
	"sync/atomic"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

const identityFailurePhases = 3

// JobFailures aggregates only the six identity kind/phase combinations without retaining causes.
type JobFailures struct {
	counts [2 * identityFailurePhases]atomic.Uint64
}

// ReportFailure records locally without I/O, locks, allocation or retaining private diagnostics.
func (reporter *JobFailures) ReportFailure(kind jobs.Kind, phase application.JobPollPhase, _ error) {
	if (kind != jobs.ProvisionIdentity && kind != jobs.DeactivateIdentity) ||
		phase < application.PollQuarantine || phase > application.PollExecution {
		return
	}

	index := int(kind-jobs.ProvisionIdentity)*identityFailurePhases + int(phase-application.PollQuarantine)
	reporter.counts[index].Add(1)
}

// Flush emits bounded numeric observations outside the polling/execution goroutine.
func (reporter *JobFailures) Flush(ctx context.Context, logger *slog.Logger) {
	for index := range reporter.counts {
		count := reporter.counts[index].Swap(0)
		if count == 0 {
			continue
		}

		logger.WarnContext(ctx, "worker.poll_failures",
			"kind", int(jobs.ProvisionIdentity)+index/identityFailurePhases,
			"phase", int(application.PollQuarantine)+index%identityFailurePhases, "count", count)
	}
}
