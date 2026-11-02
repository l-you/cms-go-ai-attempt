package worker

import (
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/config"
	"github.com/RevoTale/cms-go/internal/telemetry"
)

func composePoller(
	configuration config.Worker, directory *admin.Directory,
	manager, heartbeat *postgres.JobLeaseManager, claimer *postgres.JobClaimer, failures *telemetry.JobFailures,
) (*application.IdentityPoller, error) {
	executor, err := application.NewIdentityExecutor(application.IdentityExecutorOptions{
		Reader: manager, Dispatcher: manager, Directory: directory, Results: manager, Completer: manager,
	})
	if err != nil {
		return nil, fmt.Errorf("compose identity execution: %w", err)
	}

	outcomes, err := application.NewIdentityOutcomeExecutor(application.IdentityOutcomeExecutorOptions{
		Executor: executor, Failures: manager, Unverified: manager, Retries: manager,
	})
	if err != nil {
		return nil, fmt.Errorf("compose identity outcomes: %w", err)
	}

	runner, err := application.NewLeaseRunner(outcomes, heartbeat, configuration.Grant)
	if err != nil {
		return nil, fmt.Errorf("compose lease supervision: %w", err)
	}

	poller, err := application.NewIdentityPoller(application.IdentityPollerOptions{
		Claimer: claimer, Expiry: manager, Runner: runner, Reporter: failures,
		Grant: configuration.Grant, IdleWait: configuration.IdleWait, ErrorWait: configuration.ErrorWait,
		StorageTimeout: configuration.StorageTimeout, ClaimTimeout: configuration.ClaimTimeout,
	})
	if err != nil {
		return nil, fmt.Errorf("compose identity polling: %w", err)
	}

	return poller, nil
}
