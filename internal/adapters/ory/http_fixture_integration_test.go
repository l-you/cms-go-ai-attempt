//go:build integration

package ory_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const fixtureHTTPTimeout = time.Second

var errFixtureReady = errors.New("ory fixture is not ready")

type fixtureReply struct {
	status   int
	location string
	body     []byte
	cookies  []*http.Cookie
}

func (fixture *oryFixture) probeReady(ctx context.Context) error {
	response, err := fixtureResponse(ctx, fixture.adminURL+"/health/ready")
	if err != nil {
		return err
	}

	if response.status != http.StatusOK {
		return fmt.Errorf("%w: %d", errFixtureReady, response.status)
	}

	return nil
}

func (fixture *oryFixture) response(t *testing.T, address string) fixtureReply {
	t.Helper()

	response, err := fixtureResponse(t.Context(), address)
	require.NoError(t, err)

	return response
}

func fixtureResponse(parent context.Context, address string) (fixtureReply, error) {
	ctx, cancel := context.WithTimeout(parent, fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return fixtureReply{}, fmt.Errorf("create fixture request: %w", err)
	}

	return sendFixtureRequest(request)
}

func sendFixtureRequest(request *http.Request) (fixtureReply, error) {
	var client http.Client

	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	defer client.CloseIdleConnections()

	response, err := client.Do(request)
	if err != nil {
		return fixtureReply{}, fmt.Errorf("perform fixture request: %w", err)
	}

	body, readErr := io.ReadAll(io.LimitReader(response.Body, fixtureLogLimit))

	closeErr := response.Body.Close()
	if readErr != nil || closeErr != nil {
		return fixtureReply{}, fmt.Errorf("read fixture response: %w", errors.Join(readErr, closeErr))
	}

	return fixtureReply{
		status: response.StatusCode, location: response.Header.Get("Location"),
		body: body, cookies: response.Cookies(),
	}, nil
}
