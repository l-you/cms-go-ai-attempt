package load_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestLoadDatabaseBoundary(t *testing.T) {
	t.Parallel()

	for _, address := range []string{
		"postgres://fixture:fixture@postgres:5432/cms?sslmode=disable",
		"postgresql://fixture:fixture@127.0.0.1:5432/cms",
		"postgres://fixture:fixture@[::1]:5432/cms",
	} {
		require.NoError(t, load.ValidateLocalDatabase(address))
	}

	for _, address := range []string{
		"", "postgres://fixture:fixture@production.example:5432/cms",
		"postgres://fixture:fixture@postgres:5432/production",
		"postgres://fixture:fixture@postgres:5433/cms",
		"postgres://fixture:fixture@postgres:5432/cms?host=production.example",
		"postgres://fixture:fixture@postgres:5432/cms#fragment", "https://postgres:5432/cms",
	} {
		err := load.ValidateLocalDatabase(address)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "fixture")
		assert.NotContains(t, err.Error(), "production.example")
	}
}

func TestProbeEnvironment(t *testing.T) {
	t.Parallel()

	result := load.ProbeEnvironment([]string{"PATH=/bin", "CMS_ENV=test", "CMS_DATABASE_URL=stale"},
		"private-fixture", "127.0.0.1:12345")
	assert.Equal(t, []string{"PATH=/bin", "CMS_ENV=production", "CMS_LISTEN=127.0.0.1:12345",
		"CMS_DATABASE_URL=private-fixture", "CMS_ALLOWED_ORIGINS=https://cms.example.test",
		"CMS_PUBLIC_ORIGIN=https://cms.example.test", "CMS_ORY_PUBLIC_ORIGIN=http://127.0.0.1:1"}, result)
}
