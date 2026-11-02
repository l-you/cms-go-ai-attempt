package admin_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const (
	jsonMediaType = "application/json"
	commandUUID   = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"
	identityUUID  = "c3de93d8-9bdc-4415-bc38-c9da46f13049"
	mailbox       = "editor@example.test"
	validReply    = `{
 "id": "c3de93d8-9bdc-4415-bc38-c9da46f13049",
 "schema_id": "cms",
 "external_id": "017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
 "state": "active",
 "traits": {"email": "editor@example.test"}
}`
)

func directoryInputs(t *testing.T) (identifier.ID, identity.Email) {
	t.Helper()

	commandID, err := identifier.Parse(commandUUID)
	require.NoError(t, err)
	email, err := identity.ParseEmail(mailbox)
	require.NoError(t, err)

	return commandID, email
}

func directoryFixture(t *testing.T, handler http.HandlerFunc, timeout time.Duration) *admin.Directory {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	directory, err := admin.NewDirectory(server.URL, timeout)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)

	return directory
}
