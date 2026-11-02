package application_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestIdentityFailureEvidenceValidatesAndRedacts(t *testing.T) {
	t.Parallel()

	for _, evidence := range []application.IdentityFailureEvidence{
		{Kind: application.IdentityRejected, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityUncertain, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityRetryable, RetryAfter: time.Second, RetryAllowed: true},
		{Kind: application.IdentityRetryable, RetryAfter: 0, RetryAllowed: true},
		{Kind: application.IdentityRetryable, RetryAfter: 0, RetryAllowed: false},
	} {
		cause := fmt.Errorf("private response traits: %w", context.Canceled)
		failure, err := application.NewIdentityFailureError(evidence, cause)
		require.NoError(t, err)

		copied, valid := failure.Evidence()
		require.True(t, valid)
		assert.Equal(t, evidence, copied)
		require.ErrorIs(t, failure, context.Canceled)
		assert.NotContains(t, fmt.Sprintf("%v / %#v", failure, failure), "private response traits")
	}

	for _, evidence := range []application.IdentityFailureEvidence{
		{Kind: 0, RetryAfter: 0, RetryAllowed: false},
		{Kind: 4, RetryAfter: 0, RetryAllowed: false},
		{Kind: application.IdentityRejected, RetryAfter: 0, RetryAllowed: true},
		{Kind: application.IdentityUncertain, RetryAfter: time.Second, RetryAllowed: false},
		{Kind: application.IdentityRetryable, RetryAfter: -1, RetryAllowed: true},
		{Kind: application.IdentityRetryable, RetryAfter: time.Second, RetryAllowed: false},
	} {
		failure, err := application.NewIdentityFailureError(evidence, nil)
		require.Error(t, err)

		_, valid := failure.Evidence()
		assert.False(t, valid)
	}
}
