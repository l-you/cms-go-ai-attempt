package authentication

import (
	"net/http"
	"net/netip"

	"github.com/RevoTale/cms-go/internal/transport/requestmeta"
)

// ReadInput uses only the actual socket peer and trusted process correlation, never forwarding headers.
func ReadInput(request *http.Request) Input {
	var input Input

	if request == nil {
		return input
	}

	input.Credential = ReadCredential(request)
	input.Audit.RequestID = requestmeta.ID(request.Context())

	peer, err := netip.ParseAddrPort(request.RemoteAddr)
	if err == nil {
		input.Peer = peer.Addr()
	}

	return input
}
