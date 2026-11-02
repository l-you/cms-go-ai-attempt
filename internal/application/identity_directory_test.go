package application_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestIdentityAdministrationErrorRetainsClassificationAndRedacts(t *testing.T) {
	t.Parallel()

	private := rand.Text()
	cause := fmt.Errorf("provider details %s: %w", private, context.Canceled)
	failure := application.IdentityAdministrationUnavailable(cause)
	require.ErrorIs(t, failure, cause)
	require.ErrorIs(t, failure, application.ErrIdentityAdministrationUnavailable)
	assert.NotContains(t, fmt.Sprintf("%v / %#v", failure, failure), private)
}
