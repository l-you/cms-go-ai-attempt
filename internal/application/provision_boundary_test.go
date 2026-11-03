package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const (
	provisionAfterWrites       = "after local writes"
	provisionBeforeTransaction = "before transaction"
	provisionZeroRequest       = "zero request"
)

func TestProvisioningConflictPreservesCauseWithoutDiagnosticDisclosure(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Owner, true)
	fixture := newProvisionFixture(t, auth.user)
	fixture.acceptError = errors.Join(application.ErrCommandConflict, errPrivateProvision)
	service, err := application.NewProvisioning(fixture)
	require.NoError(t, err)
	receipt, err := service.Provision(ctx, fixtureScope(ctx, t, auth), ownerProvisionRequest(t))
	require.ErrorIs(t, err, application.ErrCommandConflict)
	require.ErrorIs(t, err, errPrivateProvision)
	require.NotErrorIs(t, err, application.ErrProvisionUnavailable)
	assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), errPrivateProvision.Error())
	assert.False(t, receipt.Valid())
	assert.False(t, fixture.committed)
}

func TestProvisioningCancellationPreventsAcceptanceOrCommit(t *testing.T) {
	t.Parallel()

	for _, phase := range []string{provisionBeforeTransaction, "after actor lock", provisionAfterWrites} {
		t.Run(phase, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Owner, true)
			fixture := newProvisionFixture(t, auth.user)
			service, err := application.NewProvisioning(fixture)
			require.NoError(t, err)
			scope := fixtureScope(ctx, t, auth)

			switch phase {
			case provisionBeforeTransaction:
				cancel()
			case "after actor lock":
				fixture.lockHook = cancel
			case provisionAfterWrites:
				fixture.acceptHook = cancel
			}

			receipt, err := service.Provision(ctx, scope, ownerProvisionRequest(t))
			require.ErrorIs(t, err, context.Canceled)
			assert.False(t, receipt.Valid())
			assert.False(t, fixture.committed)

			if phase != provisionAfterWrites {
				assert.Zero(t, fixture.accepts)
			}

			if phase == provisionBeforeTransaction {
				assert.Zero(t, fixture.transactions)
			}
		})
	}
}

func TestProvisioningInvalidReceiptRollsBackAcceptance(t *testing.T) {
	t.Parallel()

	for _, malformed := range []string{"", "880052ae-d32c-4b56-b82d-0dc711080910"} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		t.Cleanup(cancel)
		auth := newAuthFixture(t, identity.Owner, true)
		fixture := newProvisionFixture(t, auth.user)
		fixture.jobID = identifier.ID{}

		if malformed != "" {
			id, err := identifier.Parse(malformed)
			require.NoError(t, err)

			fixture.jobID = id
		}

		service, err := application.NewProvisioning(fixture)
		require.NoError(t, err)
		receipt, err := service.Provision(ctx, fixtureScope(ctx, t, auth), ownerProvisionRequest(t))
		require.ErrorIs(t, err, application.ErrProvisionUnavailable)
		assert.False(t, receipt.Valid())
		assert.False(t, fixture.committed)
		assert.Equal(t, 1, fixture.accepts)
	}
}

func TestProvisioningRejectsUnboundedUnconstructedAndMissingPortsBeforeIO(t *testing.T) {
	t.Parallel()

	_, err := application.NewProvisioning(nil)
	require.Error(t, err)

	for _, scenario := range []string{
		"nil context", "unbounded", "nil authorization", "nil service", provisionZeroRequest,
	} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Owner, true)
			fixture := newProvisionFixture(t, auth.user)
			service, err := application.NewProvisioning(fixture)
			require.NoError(t, err)

			var authorization application.Authorization = fixtureScope(ctx, t, auth)

			operation, request := ctx, ownerProvisionRequest(t)

			switch scenario {
			case "nil context":
				operation = nil
			case "unbounded":
				operation = context.Background()
			case "nil authorization":
				authorization = nil
			case "nil service":
				service = nil
			case provisionZeroRequest:
				request = identity.ProvisionRequest{}
			}

			receipt, err := service.Provision(operation, authorization, request)
			require.Error(t, err)

			if scenario == provisionZeroRequest {
				require.ErrorIs(t, err, application.ErrInvalidProvisionRequest)
				require.NotErrorIs(t, err, application.ErrProvisionUnavailable)
			}

			assert.False(t, receipt.Valid())
			assert.Zero(t, fixture.transactions)
			assert.Zero(t, auth.sessionCalls.Load())
		})
	}
}
