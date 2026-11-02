//go:build integration

package ory_test

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/api"
	"github.com/RevoTale/cms-go/internal/config"
)

func (fixture *oryFixture) startAPI(t *testing.T) (string, *fixtureLogs) {
	t.Helper()

	return fixture.startAPIWithOrigin(t, fixture.publicURL)
}

func (fixture *oryFixture) startAPIWithOrigin(t *testing.T, origin string, settings ...string) (string, *fixtureLogs) {
	t.Helper()

	var listen net.ListenConfig

	reservation, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	release := sync.OnceFunc(func() { assert.NoError(t, reservation.Close()) })
	t.Cleanup(release)

	address := reservation.Addr().String()
	environment := []string{
		fixtureProductionEnvironment, "CMS_LISTEN=" + address, "CMS_DATABASE_URL=" + fixture.database.apiURL,
		"CMS_ALLOWED_ORIGINS=https://cms.example.test", "CMS_PUBLIC_ORIGIN=https://cms.example.test",
		"CMS_ORY_PUBLIC_ORIGIN=" + origin,
	}
	configuration, err := config.Load(append(environment, settings...))
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.WithoutCancel(t.Context()))
	logs := &fixtureLogs{mutex: sync.Mutex{}, data: nil}
	done := make(chan error, 1)

	t.Cleanup(func() {
		cancel()

		select {
		case runErr := <-done:
			assert.NoError(t, runErr)
		case <-time.After(2 * fixtureCleanupTimeout):
			t.Error("owned API did not stop within cleanup budget")
		}
	})
	release()

	go func() { done <- api.Run(ctx, configuration, slog.New(slog.NewJSONHandler(logs, nil))) }()

	require.Eventually(t, func() bool { return logs.contains("api.listening") },
		fixtureCleanupTimeout, fixturePollInterval, "owned API did not become ready")

	return "http://" + address, logs
}

func apiViewerReply(t *testing.T, endpoint, token string, cookies ...*http.Cookie) fixtureReply {
	t.Helper()

	reply := apiGraphQLReply(t, endpoint, token,
		`{"query":"{viewer{id role} again:viewer{id role}}"}`, cookies...)
	require.Equal(t, http.StatusOK, reply.status)

	return reply
}

func apiGraphQLReply(t *testing.T, endpoint, token, body string, cookies ...*http.Cookie) fixtureReply {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureHTTPTimeout)
	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+"/graphql", strings.NewReader(body))
	require.NoError(t, err)

	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}

	reply, err := sendFixtureRequest(request)
	require.NoError(t, err)

	return reply
}
