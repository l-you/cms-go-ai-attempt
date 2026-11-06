// Package admin implements private Ory identity I/O, never public API wiring.
package admin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/RevoTale/cms-go/internal/adapters/ory/internal/adminhttp"
	"github.com/RevoTale/cms-go/internal/application"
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
	timeout   time.Duration
	admission chan struct{}
}

var _ application.IdentityDirectory = (*Directory)(nil)

// NewDirectory accepts a trusted private-service origin; deployment enforces private reachability.
func NewDirectory(origin string, timeout time.Duration) (*Directory, error) {
	client, address, err := adminhttp.New(origin, timeout)
	if err != nil {
		return nil, errConfiguration
	}

	return &Directory{origin: address, client: client, timeout: timeout, admission: make(chan struct{}, 1)}, nil
}

// CloseIdleConnections releases owned transport resources during worker shutdown.
func (directory *Directory) CloseIdleConnections() { directory.client.CloseIdleConnections() }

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
