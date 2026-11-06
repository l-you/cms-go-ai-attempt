package graphql_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

type deniedProvisionStore struct{}

var errUnexpectedProvisionTransaction = errors.New("denied command reached transaction")

func (deniedProvisionStore) TransactProvision(_ context.Context, _ func(application.ProvisionTransaction) error) error {
	return errUnexpectedProvisionTransaction
}

func newDeniedProvisioning(t *testing.T) *application.Provisioning {
	t.Helper()

	service, err := application.NewProvisioning(deniedProvisionStore{})
	require.NoError(t, err)

	return service
}

func quoteGraphQL(t *testing.T, query string) string {
	t.Helper()

	encoded, err := json.Marshal(query)
	require.NoError(t, err)

	return string(encoded)
}

func allowFixtureJob(netip.Addr, time.Time) bool { return true }
