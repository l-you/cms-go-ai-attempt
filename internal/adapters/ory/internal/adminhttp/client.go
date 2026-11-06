// Package adminhttp owns HTTP transport defaults for private Ory adapters.
package adminhttp

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MaximumResponseBytes bounds private Ory headers and response bodies.
const MaximumResponseBytes = 64 * 1024

const maximumTimeout = 5 * time.Second

var errConfiguration = errors.New("invalid private Ory endpoint configuration")

// New configures one bounded HTTP client for a trusted private-service origin.
func New(origin string, timeout time.Duration) (*http.Client, *url.URL, error) {
	address, err := url.Parse(origin)
	if err != nil || timeout <= 0 || timeout > maximumTimeout || !validOrigin(address, origin) {
		return nil, nil, errConfiguration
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
	transport.MaxResponseHeaderBytes = MaximumResponseBytes

	var client http.Client

	client.Transport = &transport
	client.Timeout = timeout
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

	return &client, address, nil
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
