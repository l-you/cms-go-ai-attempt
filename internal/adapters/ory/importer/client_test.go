package importer_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/importer"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/migration"
)

func TestImporterDoesNotForwardOrDiscloseCredentialsOnFailure(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name   string
		status int
		want   error
	}{
		{"redirect", http.StatusTemporaryRedirect, importer.ErrUnavailable},
		{"refusal", http.StatusBadRequest, importer.ErrUnavailable},
		{"conflict", http.StatusConflict, importer.ErrConflict},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			credential, err := migration.ConvertPayloadPassword(strings.Repeat("01", 32), strings.Repeat("02", 512))
			require.NoError(t, err)
			phc, err := credential.PHC()
			require.NoError(t, err)
			external, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c073990")
			require.NoError(t, err)
			email, err := identity.ParseEmail("fixture@example.test")
			require.NoError(t, err)

			var requests atomic.Int32

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
				requests.Add(1)
				assert.Equal(t, "/admin/identities", request.URL.Path)
				writer.Header().Set("Location", "/must-not-follow")
				writer.WriteHeader(test.status)
				_, _ = writer.Write([]byte(phc))
			}))
			t.Cleanup(server.Close)

			service, err := importer.New(server.URL, time.Second)
			require.NoError(t, err)
			t.Cleanup(service.CloseIdleConnections)

			created, err := service.Create(t.Context(), external, email, credential)
			require.ErrorIs(t, err, test.want)
			assert.False(t, created.Valid())
			assert.EqualValues(t, 1, requests.Load())
			assert.NotContains(t, err.Error(), phc)
			assert.NoError(t, errors.Unwrap(err), "the provider reply must not survive in the error chain")
		})
	}
}

func TestImporterPreservesTimeoutAfterResponseHeaders(t *testing.T) {
	t.Parallel()

	entered := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		_, err := io.Copy(io.Discard, request.Body)
		assert.NoError(t, err)
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusCreated)
		assert.NoError(t, http.NewResponseController(writer).Flush())
		close(entered)

		select {
		case <-request.Context().Done():
		case <-t.Context().Done():
		}
	}))
	t.Cleanup(server.Close)

	service, err := importer.New(server.URL, 500*time.Millisecond)
	require.NoError(t, err)
	t.Cleanup(service.CloseIdleConnections)

	credential, err := migration.ConvertPayloadPassword(strings.Repeat("01", 32), strings.Repeat("02", 512))
	require.NoError(t, err)
	external, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	email, err := identity.ParseEmail("timeout@example.test")
	require.NoError(t, err)

	created, err := service.Create(t.Context(), external, email, credential)
	require.ErrorIs(t, err, importer.ErrUnavailable)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.False(t, created.Valid())

	select {
	case <-entered:
	default:
		t.Fatal("provider never flushed the response headers")
	}
}

func TestImporterRequiresTLSForNonLoopbackOrigins(t *testing.T) {
	t.Parallel()

	_, err := importer.New("http://ory-admin.internal:4434", time.Second)
	require.Error(t, err)
	_, err = importer.New("http://localhost:4434", time.Second)
	require.Error(t, err)
	_, err = importer.New("https://ory-admin.internal:4434", time.Second)
	require.NoError(t, err)
}
