package authentication_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/transport/authentication"
	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

func TestInputUsesOnlySocketPeerAndTrustedCorrelation(t *testing.T) {
	t.Parallel()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", nil)
	request.RemoteAddr = "[::ffff:192.0.2.1]:1234"
	request.Header.Set("X-Forwarded-For", "203.0.113.1")
	request.Header.Set("X-Request-ID", "untrusted-correlation")

	writer := httptest.NewRecorder()
	request = requestmeta.Begin(writer, request)
	input := authentication.ReadInput(request)

	assert.Equal(t, netip.MustParseAddr("::ffff:192.0.2.1"), input.Peer)
	assert.Equal(t, writer.Header().Get("X-Request-ID"), input.Audit.RequestID)
	assert.NotEqual(t, "untrusted-correlation", input.Audit.RequestID)
	assert.False(t, input.Credential.Valid())

	request.RemoteAddr = "broken"
	input = authentication.ReadInput(request)
	assert.False(t, input.Peer.IsValid())

	input = authentication.ReadInput(nil)
	assert.False(t, input.Peer.IsValid())
	assert.False(t, authentication.ReadCredential(nil).Valid())
	assert.Empty(t, input.Audit.RequestID)

	var absent *authentication.Scope

	assert.Equal(t, "[request authorization]", fmt.Sprint(absent))
	assert.Equal(t, "[request authorization]", fmt.Sprintf("%#v", absent))
}
