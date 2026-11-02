//go:build integration

package postgres_test

import (
	"testing"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestJobCompletionWaitingAcrossExpiryCannotSucceed(t *testing.T) {
	t.Parallel()

	checkJobFenceExpiryWait(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.Succeed
	})
}

func TestJobCompletionAttemptWaitAcrossExpiryCannotSucceed(t *testing.T) {
	t.Parallel()

	checkJobAttemptFenceExpiryWait(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.Succeed
	})
}

func TestJobCompletionUsesRenewedLeaseAfterLockWait(t *testing.T) {
	t.Parallel()

	checkJobFenceRenewal(t, func(manager *postgres.JobLeaseManager) jobFenceOperation {
		return manager.Succeed
	})
}
