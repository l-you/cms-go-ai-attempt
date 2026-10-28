//go:build integration

package postgres_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestLocalesSeed(t *testing.T) {
	t.Parallel()

	connection := localeConnection(t)
	rows, err := sqlgen.New(connection).ListLocales(t.Context())
	require.NoError(t, err)
	require.Len(t, rows, 8)
	assert.Equal(t, "en-US", rows[0].Code)
	assert.True(t, rows[0].IsDefault)

	want := []string{"en-US", "uk-UA", "de-DE", "hi-IN", "ja-JP", "ru-RU", "fr-FR", "es-ES"}
	got := make([]string, 0, len(rows))

	for _, row := range rows {
		got = append(got, row.Code)
		assert.True(t, row.Enabled)
		assert.NotEmpty(t, row.DisplayName)
	}

	assert.Equal(t, want, got)
}

func TestLocalesDomainAdapter(t *testing.T) {
	t.Parallel()

	reader := postgres.NewLocaleReader(localeConnection(t))
	rows, err := reader.List(t.Context())
	require.NoError(t, err)
	require.Len(t, rows, 8)
	assert.Equal(t, locale.English, rows[0].Code)
	assert.True(t, rows[0].IsDefault)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err = reader.List(ctx)
	require.Error(t, err)
}

func localeConnection(t *testing.T, tracers ...pgx.QueryTracer) *pgx.Conn {
	t.Helper()

	databaseURL := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NotEmpty(t, databaseURL, "explicit disposable test database is mandatory")
	configuration, err := pgx.ParseConfig(databaseURL)
	require.NoError(t, err)

	if len(tracers) != 0 {
		configuration.Tracer = tracers[0]
	}

	connection, err := pgx.ConnectConfig(t.Context(), configuration)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	return connection
}
