// Package admin implements private Ory identity I/O, never public API wiring.
package admin

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
)

const (
	maximumResponseBytes = 64 * 1024
	maximumTimeout       = 5 * time.Second
)

var (
	errConfiguration = errors.New("invalid private Ory directory configuration")
	errProvider      = errors.New("invalid private Ory identity response")
	errInput         = errors.New("invalid private identity input")
	errBusy          = errors.New("private identity operation already active")
)

// Directory owns one bounded private identity exchange at a time.
type Directory struct {
	origin    *url.URL
	client    *http.Client
	transport *http.Transport
	timeout   time.Duration
	admission chan struct{}
}

var _ application.IdentityDirectory = (*Directory)(nil)

// NewDirectory accepts a trusted private-service origin; deployment enforces private reachability.
func NewDirectory(origin string, timeout time.Duration) (*Directory, error) {
	address, err := url.Parse(origin)
	if err != nil || timeout <= 0 || timeout > maximumTimeout || !validOrigin(address, origin) {
		return nil, errConfiguration
	}

	var dialer net.Dialer

	dialer.Timeout = timeout

	var protocols http.Protocols

	protocols.SetHTTP1(true)

	var transport http.Transport

	transport.DialContext = dialer.DialContext
	transport.Protocols = &protocols
	transport.DisableKeepAlives = true
	transport.MaxConnsPerHost = 1
	transport.TLSHandshakeTimeout = timeout
	transport.ResponseHeaderTimeout = timeout
	transport.MaxResponseHeaderBytes = maximumResponseBytes

	var client http.Client

	client.Transport = &transport
	client.Timeout = timeout
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

	return &Directory{
		origin: address, client: &client, transport: &transport, timeout: timeout, admission: make(chan struct{}, 1),
	}, nil
}

func validOrigin(address *url.URL, raw string) bool {
	if address == nil {
		return false
	}

	return validAuthority(address) && emptyLocation(address) && address.String() == raw
}

func validAuthority(address *url.URL) bool {
	return (address.Scheme == "http" || address.Scheme == "https") &&
		address.Hostname() != "" && address.Host == strings.ToLower(address.Host) &&
		address.User == nil && address.Opaque == ""
}

func emptyLocation(address *url.URL) bool {
	return address.Path == "" && address.RawPath == "" && address.RawQuery == "" &&
		!address.ForceQuery && address.Fragment == "" && address.RawFragment == ""
}

// CloseIdleConnections releases owned transport resources during worker shutdown.
func (directory *Directory) CloseIdleConnections() { directory.transport.CloseIdleConnections() }

func unavailable(ctx context.Context, cause error) error {
	return classifiedUnavailable(ctx, application.IdentityFailureEvidence{
		Kind: application.IdentityUncertain, RetryAfter: 0, RetryAllowed: false,
	}, cause)
}

func classifiedUnavailable(ctx context.Context, evidence application.IdentityFailureEvidence, cause error) error {
	failure, err := application.NewIdentityFailureError(evidence, cause)
	if err != nil {
		return administrationUnavailable(ctx, errors.Join(err, cause))
	}

	return administrationUnavailable(ctx, failure)
}

func administrationUnavailable(ctx context.Context, cause error) error {
	failure := application.IdentityAdministrationUnavailable(errors.Join(ctx.Err(), cause))

	return fmt.Errorf("private Ory identity: %w", failure)
}
