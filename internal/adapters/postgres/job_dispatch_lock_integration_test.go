//go:build integration

package postgres_test

import (
	"testing"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestJobDispatchWaitingAcrossExpiryCannotDispatch(t *testing.T) {
	t.Parallel()

	checkJobFenceExpiryWait(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.MarkDispatched
	})
}
