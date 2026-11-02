package admin_test

import (
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestDirectoryTypedResponseFailures(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		status int
		kind   application.IdentityFailureKind
	}{
		{http.StatusBadRequest, application.IdentityRejected},
		{http.StatusForbidden, application.IdentityRejected},
		{http.StatusNotFound, application.IdentityRejected},
		{http.StatusConflict, application.IdentityRejected},
		{http.StatusTooManyRequests, application.IdentityRetryable},
		{http.StatusInternalServerError, application.IdentityUncertain},
		{http.StatusTemporaryRedirect, application.IdentityUncertain},
	} {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				writer.WriteHeader(test.status)
				_, err := io.WriteString(writer, mailbox)
				assert.NoError(t, err)
			}, time.Second)
			commandID, email := directoryInputs(t)
			_, err := directory.Create(t.Context(), commandID, email)
			evidence := identityFailureEvidence(t, err)
			assert.Equal(t, test.kind, evidence.Kind)
			assert.Equal(t, test.kind == application.IdentityRetryable, evidence.RetryAllowed)
			assert.EqualValues(t, 1, calls.Load())

			if test.status == http.StatusConflict {
				require.ErrorIs(t, err, application.ErrIdentityCommandConflict)
			}

			_, found, err := directory.Find(t.Context(), commandID, email)
			assert.False(t, found)

			if test.status == http.StatusNotFound {
				require.NoError(t, err)
			} else {
				assert.Equal(t, test.kind, identityFailureEvidence(t, err).Kind)
			}

			assert.EqualValues(t, 2, calls.Load())
		})
	}
}

func TestDirectoryRetryAfterEvidence(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		headers []string
		allowed bool
		delay   time.Duration
	}{
		{"absent", nil, true, 0},
		{"seconds", []string{"120"}, true, 2 * time.Minute},
		{"zero", []string{"0"}, true, 0},
		{"negative", []string{"-1"}, false, 0},
		{"decimal", []string{"1.5"}, false, 0},
		{"plus", []string{"+1"}, false, 0},
		{"list", []string{"1, 2"}, false, 0},
		{"far date", []string{"Fri, 31 Dec 9999 23:59:59 GMT"}, false, 0},
		{"overflow", []string{"18446744073709551616"}, false, 0},
		{"unrepresentable", []string{"9223372037"}, false, 0},
		{"duplicate", []string{"1", "2"}, false, 0},
		{"empty", []string{""}, false, 0},
		{"invalid", []string{"private provider header"}, false, 0},
		{"past", []string{"Sun, 06 Nov 1994 08:49:37 GMT"}, true, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
				for _, value := range test.headers {
					writer.Header().Add("Retry-After", value)
				}

				writer.WriteHeader(http.StatusTooManyRequests)
			}, time.Second)
			commandID, email := directoryInputs(t)
			_, err := directory.Create(t.Context(), commandID, email)
			evidence := identityFailureEvidence(t, err)
			assert.Equal(t, application.IdentityRetryable, evidence.Kind)
			assert.Equal(t, test.allowed, evidence.RetryAllowed)
			assert.Equal(t, test.delay, evidence.RetryAfter)
		})
	}
}

func identityFailureEvidence(t *testing.T, err error) application.IdentityFailureEvidence {
	t.Helper()

	require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
	assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), mailbox)
	assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), "private provider header")

	var failure application.IdentityFailureError

	require.ErrorAs(t, err, &failure)
	evidence, valid := failure.Evidence()
	require.True(t, valid)

	return evidence
}

func TestDirectoryFailureNeedsCompleteResponse(t *testing.T) {
	t.Parallel()

	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests, http.StatusConflict} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			t.Parallel()

			directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
				writer.Header().Set("Content-Length", "100")
				writer.Header().Set("Retry-After", "120")
				writer.WriteHeader(status)
				_, err := io.WriteString(writer, "{")
				assert.NoError(t, err)
			}, time.Second)
			commandID, email := directoryInputs(t)
			_, err := directory.Create(t.Context(), commandID, email)
			evidence := identityFailureEvidence(t, err)
			assert.Equal(t, application.IdentityUncertain, evidence.Kind)
			assert.False(t, evidence.RetryAllowed)
		})
	}
}

func TestDirectoryRetryAfterFutureDate(t *testing.T) {
	t.Parallel()

	directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Retry-After", time.Now().UTC().Add(5*time.Minute).Format(http.TimeFormat))
		writer.WriteHeader(http.StatusTooManyRequests)
	}, time.Second)
	commandID, email := directoryInputs(t)
	_, err := directory.Create(t.Context(), commandID, email)
	evidence := identityFailureEvidence(t, err)
	require.True(t, evidence.RetryAllowed)
	assert.Greater(t, evidence.RetryAfter, 4*time.Minute)
	assert.LessOrEqual(t, evidence.RetryAfter, 5*time.Minute)
}

func TestDirectoryPatchResponseEvidence(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		status int
		kind   application.IdentityFailureKind
	}{
		{http.StatusNotFound, 0},
		{http.StatusForbidden, application.IdentityRejected},
		{http.StatusTooManyRequests, application.IdentityRetryable},
		{http.StatusInternalServerError, application.IdentityUncertain},
	} {
		t.Run(http.StatusText(test.status), func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			directory := directoryFixture(t, func(writer http.ResponseWriter, request *http.Request) {
				calls.Add(1)
				writer.Header().Set("Content-Type", jsonMediaType)

				if request.Method == http.MethodGet {
					_, err := io.WriteString(writer, validReply)
					assert.NoError(t, err)

					return
				}

				assert.Equal(t, http.MethodPatch, request.Method)
				writer.WriteHeader(test.status)
			}, time.Second)
			target, err := identifier.Parse(identityUUID)
			require.NoError(t, err)
			changed, err := directory.Deactivate(t.Context(), target)
			assert.False(t, changed)

			if test.status == http.StatusNotFound {
				require.NoError(t, err)
			} else {
				assert.Equal(t, test.kind, identityFailureEvidence(t, err).Kind)
			}

			assert.EqualValues(t, 2, calls.Load())
		})
	}
}
