package admin_test

import (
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

func TestDirectoryChecksDeactivationTargetBeforePatch(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name        string
		body        string
		status      int
		changed     bool
		unavailable bool
		calls       int32
	}{
		{name: "active", body: validReply, status: 200, changed: true, unavailable: false, calls: 2},
		{name: "inactive", body: strings.ReplaceAll(validReply, "active", "inactive"),
			status: 200, changed: true, unavailable: false, calls: 1},
		{name: "missing", body: "{}", status: 404, changed: false, unavailable: false, calls: 1},
		{name: "foreign", body: strings.ReplaceAll(validReply, "cms", "foreign"),
			status: 200, changed: false, unavailable: true, calls: 1},
		{name: "wrongID", body: strings.ReplaceAll(validReply, identityUUID, commandUUID),
			status: 200, changed: false, unavailable: true, calls: 1},
		{name: "unknownState", body: strings.ReplaceAll(validReply, "active", "unknown"),
			status: 200, changed: false, unavailable: true, calls: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32

			directory := directoryFixture(t, func(writer http.ResponseWriter, request *http.Request) {
				calls.Add(1)
				assert.Equal(t, "/admin/identities/"+identityUUID, request.URL.Path)
				writer.Header().Set("Content-Type", jsonMediaType)

				reply := test.body

				if request.Method == http.MethodPatch {
					encoded, err := io.ReadAll(io.LimitReader(request.Body, 2048))
					assert.NoError(t, err)
					assert.JSONEq(t, `[{"op":"replace","path":"/state","value":"inactive"}]`, string(encoded))
					assert.Equal(t, "application/json-patch+json", request.Header.Get("Content-Type"))

					reply = strings.ReplaceAll(validReply, "active", "inactive")
				} else {
					assert.Equal(t, http.MethodGet, request.Method)
				}

				writer.WriteHeader(test.status)
				_, err := io.WriteString(writer, reply)
				assert.NoError(t, err)
			}, time.Second)
			target, err := identifier.Parse(identityUUID)
			require.NoError(t, err)

			changed, err := directory.Deactivate(t.Context(), target)
			if test.unavailable {
				require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, test.changed, changed)
			assert.Equal(t, test.calls, calls.Load(), "invalid target must never reach PATCH")
		})
	}
}
