//go:build integration && resource

package ory_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/load"
)

var errResourceDestination = errors.New("protected workload requires literal loopback HTTP")

func TestAPIProtectedResourceProbe(t *testing.T) {
	bundle, reportPath := protectedResourceExport(t)

	root, err := filepath.Abs("../../..")
	require.NoError(t, err)

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginBrowser(t, account)
	userID, err := identifier.Parse(fixture.createLocalMapping(t, account))
	require.NoError(t, err)
	credential, err := application.NewCookieCredential(authenticated.token)
	require.NoError(t, err)

	var forwarding protectedResourceTransport

	forwarding.credential = credential
	forwarding.transport.MaxConnsPerHost = 20
	forwarding.transport.MaxIdleConnsPerHost = 20
	t.Cleanup(forwarding.transport.CloseIdleConnections)

	var client http.Client

	client.Timeout, client.Transport = 20*time.Second, &forwarding

	t.Chdir(root)

	report, runErr := load.RunProtectedProbe(t.Context(), fixture.database.apiURL, load.ProtectedProbe{
		OryPublicOrigin: fixture.publicURL,
		Expected:        load.ExpectedViewer{ID: userID, Role: identity.Editor},
		AdminExportPath: bundle,
	}, &client)
	encoded, err := json.MarshalIndent(report, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(reportPath,
		append(encoded, '\n'), fixturePermissions))
	assert.NoError(t, runErr)
	assert.True(t, report.Passed)
	assert.Equal(t, 1000, report.Warmup.Successful)
	assert.Equal(t, 6000, report.Measurement.Successful)
	assert.Zero(t, report.Warmup.Failures)
	assert.Zero(t, report.Measurement.Failures)
	fixture.assertSessionLogsRedacted(t, account, authenticated)
}

func protectedResourceExport(t *testing.T) (string, string) {
	t.Helper()

	if os.Getenv("CMS_TEST_ADMIN_EXPORT") != "1" {
		return "", "docs/reports/p03-protected-provision-resource.json"
	}

	bundle, err := filepath.Abs("../../../admin/out")
	require.NoError(t, err)
	require.FileExists(t, "../../../admin/out/cms-admin.json")

	return bundle, "docs/reports/p04-admin-export-protected-resource.json"
}

type protectedResourceTransport struct {
	credential application.Credential
	transport  http.Transport
}

func (forwarding *protectedResourceTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	address, err := netip.ParseAddr(request.URL.Hostname())
	if err != nil || !address.IsLoopback() || request.URL.Scheme != "http" {
		return nil, errResourceDestination
	}

	owned := request.Clone(request.Context())
	owned.Header.Set("Cookie", fixtureSessionCookieName+"="+forwarding.credential.Value())

	response, err := forwarding.transport.RoundTrip(owned)
	if err != nil {
		return nil, errResourceDestination
	}

	return response, nil
}
