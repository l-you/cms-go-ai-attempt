package admin_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestDirectoryExactCreateAndFindProtocol(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	directory := directoryFixture(t, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)
		assert.Equal(t, 1, request.ProtoMajor)
		assert.True(t, request.Close)
		assert.Empty(t, request.URL.RawQuery)
		assert.Empty(t, request.Header.Get("Authorization"))
		assert.Empty(t, request.Header.Get("Cookie"))
		writer.Header().Set("Content-Type", jsonMediaType)

		switch request.Method {
		case http.MethodPost:
			assert.Equal(t, "/admin/identities", request.URL.Path)
			assert.Equal(t, "application/json", request.Header.Get("Content-Type"))
			encoded, err := io.ReadAll(io.LimitReader(request.Body, 2048))
			assert.NoError(t, err)
			assert.JSONEq(t, `{
    "schema_id": "cms", "external_id": "017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
    "state": "active", "traits": {"email": "editor@example.test"}
   }`, string(encoded))
			writer.WriteHeader(http.StatusCreated)
		case http.MethodGet:
			assert.Equal(t, "/admin/identities/by/external/"+commandUUID, request.URL.Path)
		default:
			assert.Fail(t, "unexpected private identity method")
		}

		_, err := io.WriteString(writer, validReply)
		assert.NoError(t, err)
	}, time.Second)
	commandID, email := directoryInputs(t)
	created, err := directory.Create(t.Context(), commandID, email)
	require.NoError(t, err)
	assert.Equal(t, identityUUID, created.String())
	resolved, found, err := directory.Find(t.Context(), commandID, email)
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, created, resolved)
	assert.EqualValues(t, 2, calls.Load())
}

func TestDirectoryRejectsUnverifiedProviderFacts(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		status      int
		contentType string
		body        string
	}{
		{name: "syntax", status: 200, contentType: jsonMediaType, body: "{"},
		{name: "trailing", status: 200, contentType: jsonMediaType, body: validReply + "{}"},
		{name: "media", status: 200, contentType: "text/html", body: validReply},
		{name: "oversized", status: 200, contentType: jsonMediaType, body: strings.Repeat(" ", 65537)},
		{name: "schema", status: 200, contentType: jsonMediaType,
			body: strings.ReplaceAll(validReply, "cms", "foreign")},
		{name: "state", status: 200, contentType: jsonMediaType,
			body: strings.ReplaceAll(validReply, "active", "inactive")},
		{name: "command", status: 200, contentType: jsonMediaType,
			body: strings.ReplaceAll(validReply, commandUUID, identityUUID)},
		{name: "identity", status: 200, contentType: jsonMediaType,
			body: strings.ReplaceAll(validReply, identityUUID, "invalid")},
		{name: "mailbox", status: 200, contentType: jsonMediaType,
			body: strings.ReplaceAll(validReply, mailbox, "other@example.test")},
		{name: "traits", status: 200, contentType: jsonMediaType,
			body: strings.ReplaceAll(validReply, `{"email": "editor@example.test"}`, "null")},
		{name: "provider", status: 500, contentType: jsonMediaType, body: mailbox},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			directory := directoryFixture(t, func(writer http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				writer.Header().Set("Content-Type", test.contentType)
				writer.WriteHeader(test.status)
				_, err := io.WriteString(writer, test.body)
				assert.NoError(t, err)
			}, time.Second)
			commandID, email := directoryInputs(t)
			actual, found, err := directory.Find(t.Context(), commandID, email)
			require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
			assert.False(t, found)
			assert.Equal(t, identifier.ID{}, actual)
			assert.NotContains(t, fmt.Sprintf("%v / %#v", err, err), mailbox)
			assert.EqualValues(t, 1, calls.Load(), "provider errors must never be retried")
		})
	}
}
