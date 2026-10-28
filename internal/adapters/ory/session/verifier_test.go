package session_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/session"
	"github.com/RevoTale/cms-go/internal/application"
)

const providerSecret = "provider secret"

const validSession = `{"id":"550e8400-e29b-41d4-a716-446655440000","active":true,
"expires_at":"2099-01-01T00:00:00Z","identity":{
"id":"550e8400-e29b-41d4-a716-446655440001","state":"active","schema_id":"cms",
"traits":{"email":"person@example.test"}}}`

func TestVerifierConfiguration(t *testing.T) {
	t.Parallel()

	for _, address := range []string{"", "/relative", "ftp://localhost", "https://user:pass@ory.test",
		"https://ory.test/path", "https://ory.test?query=yes", "https://ory.test#fragment"} {
		t.Run(address, func(t *testing.T) {
			t.Parallel()

			_, err := session.NewVerifier(address, time.Second)
			require.Error(t, err)
		})
	}

	_, err := session.NewVerifier("http://ory.test", 0)
	require.Error(t, err)
}

func TestVerifierForwardsOnlySessionCredential(t *testing.T) {
	t.Parallel()

	for _, cookie := range []bool{false, true} {
		t.Run(map[bool]string{false: "bearer", true: "cookie"}[cookie], func(t *testing.T) {
			t.Parallel()

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				assert.Equal(t, "/sessions/whoami", request.URL.RequestURI())
				assert.Equal(t, http.MethodGet, request.Method)
				assert.Equal(t, "application/json", request.Header.Get("Accept"))

				if cookie {
					assert.Empty(t, request.Header.Get("Authorization"))
					assert.Equal(t, "ory_kratos_session=opaque-session", request.Header.Get("Cookie"))
				} else {
					assert.Empty(t, request.Header.Get("Cookie"))
					assert.Equal(t, "Bearer opaque-session", request.Header.Get("Authorization"))
				}

				writer.Header().Set("Content-Type", "application/json")
				_, err := writer.Write([]byte(validSession))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			verifier, err := session.NewVerifier(provider.URL, time.Second)
			require.NoError(t, err)
			t.Cleanup(verifier.CloseIdleConnections)

			credential, err := application.NewBearerCredential("opaque-session")
			if cookie {
				credential, err = application.NewCookieCredential("opaque-session")
			}

			require.NoError(t, err)
			actual, err := verifier.Verify(t.Context(), credential)
			require.NoError(t, err)
			assert.Equal(t, "550e8400-e29b-41d4-a716-446655440001", actual.ID.String())
			assert.Equal(t, "person@example.test", actual.Email.String())
		})
	}
}

func TestVerifierRejectsProviderResponses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		body   string
		status int
		want   error
	}{
		{name: "unauthorized", body: providerSecret, status: 401, want: application.ErrUnauthenticated},
		{name: "forbidden", body: providerSecret, status: 403, want: application.ErrUnauthenticated},
		{name: "outage", body: providerSecret, status: 500, want: application.ErrAuthenticationUnavailable},
		{name: "redirect", body: "", status: 307, want: application.ErrAuthenticationUnavailable},
		{name: "malformed", body: "{secret", status: 200, want: application.ErrAuthenticationUnavailable},
		{name: "trailing", body: validSession + "{}", status: 200, want: application.ErrAuthenticationUnavailable},
		{name: "oversized", body: strings.Repeat(" ", 65537), status: 200, want: application.ErrAuthenticationUnavailable},
		{name: "inactive", body: strings.Replace(validSession, "true", "false", 1),
			status: 200, want: application.ErrUnauthenticated},
		{name: "expired", body: strings.Replace(validSession, "2099", "2000", 1),
			status: 200, want: application.ErrUnauthenticated},
		{name: "wrong schema", body: strings.Replace(validSession, "cms", "other", 1),
			status: 200, want: application.ErrUnauthenticated},
		{name: "disabled", body: strings.Replace(validSession, "active\",", "inactive\",", 1),
			status: 200, want: application.ErrUnauthenticated},
		{name: "missing identity", body: "{}", status: 200, want: application.ErrUnauthenticated},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Location", "http://127.0.0.1:1/admin/identities")
				writer.WriteHeader(test.status)
				_, err := writer.Write([]byte(test.body))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			verifier, err := session.NewVerifier(provider.URL, time.Second)
			require.NoError(t, err)
			t.Cleanup(verifier.CloseIdleConnections)

			credential, err := application.NewBearerCredential("opaque-session")
			require.NoError(t, err)

			_, err = verifier.Verify(t.Context(), credential)
			require.ErrorIs(t, err, test.want)
			assert.NotContains(t, err.Error(), "secret")
			assert.NotContains(t, err.Error(), provider.URL)
		})
	}
}

func TestVerifierCancellationAndInvalidCredential(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32

	entered := make(chan struct{})
	ended := make(chan struct{})

	provider := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, request *http.Request) {
		requests.Add(1)
		close(entered)
		<-request.Context().Done()
		close(ended)
	}))
	t.Cleanup(provider.Close)

	verifier, err := session.NewVerifier(provider.URL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	_, err = verifier.Verify(t.Context(), application.Credential{})
	require.ErrorIs(t, err, application.ErrUnauthenticated)
	assert.Zero(t, requests.Load())

	credential, err := application.NewBearerCredential("opaque-session")
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	result := make(chan error, 1)

	go func() {
		_, verifyErr := verifier.Verify(ctx, credential)
		result <- verifyErr
	}()

	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("provider did not receive the actual HTTP request")
	}

	cancel()

	select {
	case err = <-result:
		require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("verification did not stop after cancellation")
	}

	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("provider did not observe request cancellation")
	}
}

func TestVerifierNeverFollowsProviderRedirect(t *testing.T) {
	t.Parallel()

	var privateRequests atomic.Int32

	private := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		privateRequests.Add(1)
		writer.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(private.Close)

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, private.URL+"/admin/identities", http.StatusTemporaryRedirect)
	}))
	t.Cleanup(provider.Close)

	verifier, err := session.NewVerifier(provider.URL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential("opaque-session")
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
	assert.Zero(t, privateRequests.Load(), "credentials must never be redirected to private endpoints")
}

func TestVerifierRejectsInvalidIdentityFacts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		before string
		after  string
	}{
		{name: "session ID", before: "550e8400-e29b-41d4-a716-446655440000", after: "invalid"},
		{name: "identity ID", before: "550e8400-e29b-41d4-a716-446655440001", after: "invalid"},
		{name: "mailbox", before: "person@example.test", after: "not-an-email"},
		{name: "missing traits", before: "traits", after: "unrelated"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				_, err := writer.Write([]byte(strings.Replace(validSession, test.before, test.after, 1)))
				assert.NoError(t, err)
			}))
			t.Cleanup(provider.Close)

			verifier, err := session.NewVerifier(provider.URL, time.Second)
			require.NoError(t, err)
			t.Cleanup(verifier.CloseIdleConnections)

			credential, err := application.NewBearerCredential("opaque-session")
			require.NoError(t, err)
			_, err = verifier.Verify(t.Context(), credential)
			require.ErrorIs(t, err, application.ErrUnauthenticated)
		})
	}
}

func TestVerifierRejectsTruncatedTransport(t *testing.T) {
	t.Parallel()

	provider := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Length", "900")
		_, err := writer.Write([]byte(validSession))
		assert.NoError(t, err)
	}))
	t.Cleanup(provider.Close)

	verifier, err := session.NewVerifier(provider.URL, time.Second)
	require.NoError(t, err)
	t.Cleanup(verifier.CloseIdleConnections)

	credential, err := application.NewBearerCredential("opaque-session")
	require.NoError(t, err)
	_, err = verifier.Verify(t.Context(), credential)
	require.ErrorIs(t, err, application.ErrAuthenticationUnavailable)
}
