package application_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestIdentityOutcomeOutermostEvidenceWins(t *testing.T) {
	t.Parallel()

	retry := outcomeProviderFailure(t, application.IdentityRetryable, 0, true)
	for _, kind := range []application.IdentityFailureKind{
		application.IdentityRejected, application.IdentityUncertain,
	} {
		for _, inner := range []error{retry, &retry} {
			outer, err := application.NewIdentityFailureError(application.IdentityFailureEvidence{
				Kind: kind, RetryAfter: 0, RetryAllowed: false,
			}, inner)
			require.NoError(t, err)

			for _, cause := range []error{outer, &outer} {
				var fixture identityOutcomeFixture

				fixture.result, fixture.granted = cause, true
				require.NoError(t, fixture.outcomeExecutor(t).Execute(t.Context(), newExecutorFixture(t).lease))
				assert.Zero(t, fixture.retries, "inner retry evidence must never override outer response evidence")

				if kind == application.IdentityUncertain {
					assert.Equal(t, 1, fixture.unverified)
					assert.Zero(t, fixture.failures)
				} else {
					assert.Equal(t, 1, fixture.failures)
					assert.Zero(t, fixture.unverified)
				}
			}
		}
	}
}
