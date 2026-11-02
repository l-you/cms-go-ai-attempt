//go:build integration

package ory_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var errCrashReplyWithheld = errors.New("owned crash fixture withheld accepted reply")

type workerCrashProxy struct {
	entered chan struct{}
	resumed chan struct{}
	release chan struct{}
	creates atomic.Int32
	first   atomic.Bool
}

func workerCrashOrigin(t *testing.T, origin string, afterDispatch bool) (string, *workerCrashProxy) {
	t.Helper()

	target, err := url.Parse(origin)
	require.NoError(t, err)

	var transport http.Transport

	transport.ResponseHeaderTimeout = time.Second
	t.Cleanup(transport.CloseIdleConnections)

	var signal, resumedSignal sync.Once

	var fixture workerCrashProxy

	fixture.entered = make(chan struct{})
	fixture.resumed = make(chan struct{})
	fixture.release = make(chan struct{})
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &transport
	proxy.ModifyResponse = func(response *http.Response) error {
		if afterDispatch && response.Request.Method == http.MethodPost && response.StatusCode == http.StatusCreated {
			signal.Do(func() { close(fixture.entered) })
			<-response.Request.Context().Done()

			return errCrashReplyWithheld
		}

		return nil
	}
	proxy.ErrorHandler = func(writer http.ResponseWriter, _ *http.Request, _ error) {
		writer.WriteHeader(http.StatusBadGateway)
	}
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			fixture.creates.Add(1)
		}

		if !afterDispatch && request.Method == http.MethodGet {
			if fixture.first.CompareAndSwap(false, true) {
				signal.Do(func() { close(fixture.entered) })
				<-request.Context().Done()

				return
			}

			resumedSignal.Do(func() { close(fixture.resumed) })

			select {
			case <-fixture.release:
			case <-request.Context().Done():
				return
			}
		}

		proxy.ServeHTTP(writer, request)
	}))
	t.Cleanup(server.Close)

	return server.URL, &fixture
}
