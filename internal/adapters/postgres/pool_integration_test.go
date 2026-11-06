//go:build integration

package postgres_test

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
)

func TestDatabasePoolBounds(t *testing.T) {
	t.Parallel()

	databaseURL := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NotEmpty(t, databaseURL)
	parsed, err := url.Parse(databaseURL)
	require.NoError(t, err)

	query := parsed.Query()
	query.Set("pool_max_conns", "100")
	query.Set("pool_min_conns", "20")
	parsed.RawQuery = query.Encode()
	pool, err := postgres.Open(t.Context(), parsed.String(), 4)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	configuration := pool.Config()
	assert.EqualValues(t, 4, configuration.MaxConns)
	assert.Zero(t, configuration.MinConns)
	assert.Zero(t, configuration.MinIdleConns)
	assert.Equal(t, 32, configuration.ConnConfig.StatementCacheCapacity)
	assert.Equal(t, 32, configuration.ConnConfig.DescriptionCacheCapacity)
	assert.Equal(t, 3*time.Second, configuration.ConnConfig.ConnectTimeout)
	assert.Equal(t, time.Second, configuration.PingTimeout)
}

func TestDatabasePoolFailures(t *testing.T) {
	t.Parallel()

	_, err := postgres.Open(t.Context(), "postgres://secret%/cms", 4)
	require.Error(t, err)
	assert.NotContains(t, fmt.Sprintf("%+v %#v", err, err), "secret")
	_, err = postgres.Open(t.Context(), os.Getenv("CMS_TEST_DATABASE_URL"), 0)
	require.Error(t, err)

	parsed, err := url.Parse(os.Getenv("CMS_TEST_DATABASE_URL"))
	require.NoError(t, err)

	parsed.Host = net.JoinHostPort(parsed.Hostname(), "1")
	parsed.User = url.UserPassword("fixture", "secret")
	_, err = postgres.Open(t.Context(), parsed.String(), 4)
	require.Error(t, err)
	assert.NotContains(t, fmt.Sprintf("%+v %#v", err, err), "secret")
}

func TestDatabasePoolRejectsUndescribedParameterModes(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"exec", "simple_protocol"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()

			address, err := url.Parse(os.Getenv("CMS_TEST_DATABASE_URL"))
			require.NoError(t, err)

			query := address.Query()
			query.Set("default_query_exec_mode", mode)
			address.RawQuery = query.Encode()

			pool, err := postgres.Open(t.Context(), address.String(), 4)
			if pool != nil {
				t.Cleanup(pool.Close)
			}

			require.Error(t, err)
			require.Nil(t, pool)
		})
	}
}
