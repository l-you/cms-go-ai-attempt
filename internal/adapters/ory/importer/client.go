// Package importer sends validated legacy credentials through private Ory Admin.
package importer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/ory/internal/adminhttp"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/migration"
)

var (
	// ErrConflict indicates that Ory refused a duplicate identity.
	ErrConflict = errors.New("private Ory credential import conflicts with an existing identity")
	// ErrUnavailable indicates that import could not be confirmed.
	ErrUnavailable   = errors.New("private Ory credential import unavailable")
	errInput         = errors.New("invalid Ory credential import input")
	errConfiguration = errors.New("invalid Ory credential import configuration")
)

// Client creates credential-bearing identities over a trusted private-service origin.
type Client struct {
	client    *http.Client
	address   string
	admission chan struct{}
}

// New constructs a bounded client without redirects or automatic retries.
func New(origin string, timeout time.Duration) (*Client, error) {
	client, address, err := adminhttp.New(origin, timeout)
	if err != nil || !credentialOrigin(address) {
		return nil, errConfiguration
	}

	return &Client{
		client: client, address: address.JoinPath("admin", "identities").String(), admission: make(chan struct{}, 1),
	}, nil
}

func credentialOrigin(address *url.URL) bool {
	if address.Scheme == "https" {
		return true
	}

	host, err := netip.ParseAddr(address.Hostname())

	return err == nil && host.IsLoopback()
}

// CloseIdleConnections releases transport resources.
func (service *Client) CloseIdleConnections() { service.client.CloseIdleConnections() }

// Create submits a new identity for a stable import ID. It never overwrites an existing credential.
func (service *Client) Create(
	ctx context.Context, external identifier.ID, email identity.Email, credential migration.PayloadPassword,
) (identifier.ID, error) {
	if !external.Valid() || !email.Valid() {
		return identifier.ID{}, errInput
	}

	phc, err := credential.PHC()
	if err != nil {
		return identifier.ID{}, errInput
	}

	err = ctx.Err()
	if err != nil {
		return identifier.ID{}, sanitizedTransportError(err)
	}

	select {
	case service.admission <- struct{}{}:
		defer func() { <-service.admission }()
	default:
		return identifier.ID{}, ErrUnavailable
	}

	body, err := json.Marshal(newImportRequest(external.String(), email.String(), phc))
	if err != nil {
		return identifier.ID{}, ErrUnavailable
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, service.address, bytes.NewReader(body))
	if err != nil {
		return identifier.ID{}, ErrUnavailable
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("Content-Type", "application/json")

	response, err := service.client.Do(request)
	if err != nil {
		return identifier.ID{}, sanitizedTransportError(err)
	}

	return importedIdentity(ctx, response, external, email)
}

func sanitizedTransportError(cause error) error {
	var timeout net.Error

	if errors.Is(cause, context.DeadlineExceeded) || (errors.As(cause, &timeout) && timeout.Timeout()) {
		return fmt.Errorf("%w: %w", ErrUnavailable, context.DeadlineExceeded)
	}

	if errors.Is(cause, context.Canceled) {
		return fmt.Errorf("%w: %w", ErrUnavailable, context.Canceled)
	}

	return ErrUnavailable
}
