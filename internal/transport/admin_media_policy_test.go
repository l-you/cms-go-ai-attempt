package transport_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport"
)

const (
	fixtureWildcardOrigin = "https://*.example.test"
	fixtureDataScheme     = "data:"
	fixtureUploadOrigin   = "https://uploads.example.test"
	fixtureImageOrigin    = "https://images.example.test"
)

func TestAdminMediaPolicySeparatesCapabilities(t *testing.T) {
	t.Parallel()

	policy, err := readAdminMediaPolicy(t, fixtureUploadOrigin, fixtureImageOrigin)
	require.NoError(t, err)
	require.True(t, strings.HasSuffix(policy,
		"; connect-src 'self' https://uploads.example.test; img-src 'self' https://images.example.test;"))

	empty, err := readAdminMediaPolicy(t, "", "")
	require.NoError(t, err)
	require.True(t, strings.HasSuffix(empty, "; connect-src 'self'; img-src 'self';"))
}

func TestAdminMediaPolicyRejectsTheWholeUnsafePolicy(t *testing.T) {
	t.Parallel()

	for _, scope := range []struct{ name, origin string }{
		{"wildcard", fixtureWildcardOrigin},
		{"directive", "https://images.example.test;script-src"},
		{"space", "https://images.example.test 'unsafe-inline'"},
		{"credentials", "https://user:secret@images.example.test"},
		{"path", "https://images.example.test/path"},
		{"newline", "https://images.example.test\nscript-src *"},
		{"insecure remote", "http://images.example.test"},
		{"data", fixtureDataScheme},
	} {
		t.Run(scope.name, func(t *testing.T) {
			t.Parallel()

			policy, err := readAdminMediaPolicy(t, fixtureUploadOrigin, scope.origin)
			require.Error(t, err)
			require.Empty(t, policy)
			policy, err = readAdminMediaPolicy(t, scope.origin, fixtureImageOrigin)
			require.Error(t, err)
			require.Empty(t, policy)
		})
	}
}

func readAdminMediaPolicy(t *testing.T, upload, download string) (string, error) {
	t.Helper()

	admin, err := transport.NewStaticAdmin(exportedAdmin(), upload, download)
	if err != nil {
		return "", fmt.Errorf("construct static media policy: %w", err)
	}

	reply := httptest.NewRecorder()
	admin.ServeHTTP(reply, httptest.NewRequestWithContext(t.Context(), http.MethodGet, adminHome, nil))

	return reply.Header().Get("Content-Security-Policy"), nil
}
