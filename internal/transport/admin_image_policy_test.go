package transport_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport"
)

func TestStaticAdminSeparatesUploadAndImageOrigins(t *testing.T) {
	t.Parallel()

	admin, err := transport.NewStaticAdmin(exportedAdmin(), "https://uploads.example.test", "https://images.example.test")
	require.NoError(t, err)

	reply := httptest.NewRecorder()
	admin.ServeHTTP(reply, httptest.NewRequestWithContext(t.Context(), http.MethodGet, adminHome, nil))
	policy := reply.Header().Get("Content-Security-Policy")
	require.Contains(t, policy, "connect-src 'self' https://uploads.example.test;")
	require.Contains(t, policy, "img-src 'self' https://images.example.test;")
	require.Equal(t, 1, strings.Count(policy, "img-src"))
	require.NotContains(t, policy, "img-src 'self' https://uploads.example.test")
	require.NotContains(t, policy, "connect-src 'self' https://images.example.test")
	require.NotContains(t, policy, "*")
	require.NotContains(t, policy, "unsafe-inline")
}

func TestStaticAdminRejectsUnsafeImageOrigins(t *testing.T) {
	t.Parallel()

	for _, origin := range []string{fixtureWildcardOrigin, "https://images.example.test/",
		"http://images.example.test", "https://user:secret@images.example.test",
		"https://images.example.test;script-src", fixtureDataScheme, "https://images.example.test?query"} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()

			_, err := transport.NewStaticAdmin(exportedAdmin(), "", origin)
			require.Error(t, err)
		})
	}
}
