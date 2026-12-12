package transport_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/transport"
)

func TestStaticAdminRestrictsUploadConnections(t *testing.T) {
	t.Parallel()

	for _, origin := range []string{"", "https://objects.example.test", "https://objects.example.test:9443",
		"http://127.0.0.1:9000", "http://[::1]:9000"} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()

			admin, err := transport.NewStaticAdmin(exportedAdmin(), origin, "")
			require.NoError(t, err)

			response := httptest.NewRecorder()
			admin.ServeHTTP(response, httptest.NewRequestWithContext(t.Context(), http.MethodGet, adminHome, nil))
			policy := response.Header().Get("Content-Security-Policy")

			expected := "connect-src 'self'"
			if origin != "" {
				expected += " " + origin
			}

			require.Contains(t, policy, "; "+expected+";")
			require.Contains(t, policy, "script-src 'self' 'sha256-")
			require.Contains(t, policy, "form-action 'self';")
			require.NotContains(t, policy, "unsafe-inline")
			require.NotContains(t, policy, "*")
		})
	}
}

func TestStaticAdminRejectsUnsafeUploadOrigins(t *testing.T) {
	t.Parallel()

	for _, origin := range []string{
		"http://objects.example.test", fixtureWildcardOrigin, "https://objects.example.test/",
		"https://objects.example.test/uploads", "https://user:secret@objects.example.test",
		"https://objects.example.test?x=1", "https://objects.example.test#fragment",
		"https://objects.example.test;script-src", "https://objects.example.test 'unsafe-inline'",
		"https://objects.example.test\nscript-src *", fixtureDataScheme, "//objects.example.test",
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()

			_, err := transport.NewStaticAdmin(exportedAdmin(), origin, "")
			require.Error(t, err)
		})
	}
}
