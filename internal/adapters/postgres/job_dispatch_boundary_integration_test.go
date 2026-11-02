//go:build integration

package postgres_test

import (
	"testing"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestJobDispatchRejectsInvalidInputAndCallerTransaction(t *testing.T) {
	t.Parallel()

	checkJobFenceBoundary(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.MarkDispatched
	})
}
