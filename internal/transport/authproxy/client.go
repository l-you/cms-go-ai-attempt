package authproxy

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"
)

const (
	maximumQueryBytes = 4096
	maximumBodyBytes  = 16 * 1024
	maximumReplyBytes = 64 * 1024
	maximumActive     = 20
	maximumTimeout    = 5 * time.Second
)

var errGatewayConfiguration = errors.New("invalid authentication gateway configuration")

// Options distinguishes private transport origin from canonical public browser origin.
type Options struct {
	UpstreamOrigin string
	PublicOrigin   string
	Timeout        time.Duration
}

// Handler owns the bounded public gateway and never receives an Admin origin.
type Handler struct {
	limiter   *RateLimiter
	upstream  *url.URL
	public    *url.URL
	client    *http.Client
	transport *http.Transport
	timeout   time.Duration
	cookies   [3]string
	admission chan struct{}
}

// NewHandler creates a gateway without opening listeners or contacting the provider.
func NewHandler(options Options) (*Handler, error) {
	upstream, upstreamErr := url.Parse(options.UpstreamOrigin)

	public, publicErr := url.Parse(options.PublicOrigin)

	if upstreamErr != nil || publicErr != nil || options.Timeout <= 0 || options.Timeout > maximumTimeout {
		return nil, errGatewayConfiguration
	}

	if !validGatewayOrigin(upstream) || !validGatewayOrigin(public) || !validPublicScheme(public) {
		return nil, errGatewayConfiguration
	}

	public.Path = ""
	digest := sha256.Sum256([]byte(public.String() + "/auth/"))
	transport := gatewayTransport(options.Timeout)

	var client http.Client

	client.Transport = transport
	client.Timeout = options.Timeout
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

	return &Handler{
		limiter:  NewRateLimiter(),
		upstream: upstream, public: public, client: &client, transport: transport,
		timeout: options.Timeout, cookies: [3]string{
			"ory_kratos_session", "ory_kratos_continuity", "csrf_token_" + hex.EncodeToString(digest[:]),
		}, admission: make(chan struct{}, maximumActive),
	}, nil
}

func validGatewayOrigin(address *url.URL) bool {
	return address.Hostname() != "" && address.User == nil && address.Opaque == "" &&
		(address.Scheme == "http" || address.Scheme == "https") &&
		(address.Path == "" || address.Path == "/") &&
		address.RawQuery == "" && !address.ForceQuery && address.Fragment == ""
}

func validPublicScheme(address *url.URL) bool {
	if address.Scheme == "https" || address.Hostname() == "localhost" {
		return true
	}

	host, err := netip.ParseAddr(address.Hostname())

	return err == nil && host.IsLoopback()
}

func gatewayTransport(timeout time.Duration) *http.Transport {
	var dialer net.Dialer

	dialer.Timeout = timeout

	var protocols http.Protocols

	protocols.SetHTTP1(true)

	var transport http.Transport

	transport.DialContext = dialer.DialContext
	transport.Protocols = &protocols
	transport.DisableKeepAlives = true
	transport.MaxConnsPerHost = maximumActive
	transport.ResponseHeaderTimeout = timeout
	transport.TLSHandshakeTimeout = timeout
	transport.MaxResponseHeaderBytes = maximumReplyBytes

	return &transport
}

// CloseIdleConnections releases any retained transport resources during application shutdown.
func (gateway *Handler) CloseIdleConnections() { gateway.transport.CloseIdleConnections() }
