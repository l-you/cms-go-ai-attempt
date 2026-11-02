package admin_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestDirectoryRejectsConfigurationWithoutIO(t *testing.T) {
	t.Parallel()

	for _, origin := range []string{
		"", "ftp://ory", "http://user@ory", "http://ory/path", "http://ory?", "http://ory#fragment", "http://ORY",
	} {
		directory, err := admin.NewDirectory(origin, time.Second)
		require.Error(t, err)
		assert.Nil(t, directory)
	}

	for _, timeout := range []time.Duration{-1, 0, 6 * time.Second} {
		directory, err := admin.NewDirectory("http://ory:4434", timeout)
		require.Error(t, err)
		assert.Nil(t, directory)
	}
}

func TestDirectoryInvalidAndCanceledInputsNeverCallProvider(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		writer.WriteHeader(http.StatusInternalServerError)
	}, time.Second)
	commandID, email := directoryInputs(t)
	_, _, err := directory.Find(t.Context(), identifier.ID{}, email)
	require.Error(t, err)
	_, _, err = directory.Find(t.Context(), commandID, identity.Email{})
	require.Error(t, err)
	_, err = directory.Create(t.Context(), identifier.ID{}, email)
	require.Error(t, err)
	_, err = directory.Create(t.Context(), commandID, identity.Email{})
	require.Error(t, err)
	_, err = directory.Deactivate(t.Context(), identifier.ID{})
	require.Error(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, _, err = directory.Find(ctx, commandID, email)
	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, calls.Load())
}

func TestDirectoryRefusesRedirectWithoutFollowing(t *testing.T) {
	t.Parallel()

	var canaryCalls atomic.Int32

	canary := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		canaryCalls.Add(1)
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(canary.Close)

	directory := directoryFixture(t, func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, canary.URL+"/admin/identities", http.StatusTemporaryRedirect)
	}, time.Second)
	commandID, email := directoryInputs(t)
	_, err := directory.Create(t.Context(), commandID, email)
	require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
	assert.Zero(t, canaryCalls.Load())
}

func TestDirectoryRejectsLargeHeadersAndConnectionLossWithoutRetry(t *testing.T) {
	t.Parallel()

	for _, header := range []bool{true, false} {
		t.Run(map[bool]string{true: "headers", false: "disconnect"}[header], func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
				calls.Add(1)

				if !header {
					connection, _, err := http.NewResponseController(writer).Hijack()
					assert.NoError(t, err)

					if err == nil {
						assert.NoError(t, connection.Close())
					}

					return
				}

				writer.Header().Set("X-Oversized", strings.Repeat("h", 128*1024))
				writer.Header().Set("Content-Type", jsonMediaType)
				writer.WriteHeader(http.StatusCreated)
				_, err := io.WriteString(writer, validReply)
				assert.NoError(t, err)
			}, time.Second)
			commandID, email := directoryInputs(t)
			_, err := directory.Create(t.Context(), commandID, email)
			require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
			assert.EqualValues(t, 1, calls.Load(), "ambiguous effects cannot be automatically retried")
		})
	}
}
