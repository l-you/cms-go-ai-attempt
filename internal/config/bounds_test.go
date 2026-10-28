package config_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

func TestConfigIntegerBounds(t *testing.T) {
	t.Parallel()

	limits := []struct {
		key     string
		maximum int
	}{
		{key: "CMS_DB_MAX_CONNS", maximum: 20},
		{key: "CMS_GRAPHQL_BODY_BYTES", maximum: 1024 * 1024},
		{key: "CMS_GRAPHQL_DEPTH", maximum: 32},
		{key: "CMS_GRAPHQL_ALIASES", maximum: 100},
		{key: "CMS_GRAPHQL_ROOT_FIELDS", maximum: 100},
		{key: "CMS_GRAPHQL_COMPLEXITY", maximum: 2000},
		{key: "CMS_GRAPHQL_VARIABLE_DEPTH", maximum: 32},
	}

	for _, limit := range limits {
		t.Run(limit.key, func(t *testing.T) {
			t.Parallel()

			for _, number := range []int{1, limit.maximum} {
				_, err := config.Load(withConfig(limit.key, strconv.Itoa(number)))
				require.NoError(t, err)
			}

			for _, number := range []int{0, -1, limit.maximum + 1} {
				_, err := config.Load(withConfig(limit.key, strconv.Itoa(number)))
				require.Error(t, err)
			}
		})
	}
}

func TestConfigModesAndOrigins(t *testing.T) {
	t.Parallel()

	for _, mode := range []string{"development", "test"} {
		environment := withConfig("CMS_ALLOWED_ORIGINS", "http://localhost:8080,https://cms.example.test")
		environment[0] = "CMS_ENV=" + mode
		value, err := config.Load(environment)
		require.NoError(t, err)
		assert.Len(t, value.AllowedOrigins, 2)
	}

	_, err := config.Load(append(configEnvironment(), "CMS_UNKNOWN"))
	require.Error(t, err)
	_, err = config.Load(withConfig("CMS_DATABASE_URL", "postgres://secret%/cms"))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "secret")
}

func TestConfigSecretFileBounds(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "oversized")

	const excessiveBytes = 4097

	require.NoError(t, os.WriteFile(file, []byte(strings.Repeat("x", excessiveBytes)), 0o600))
	environment := append(withConfig("CMS_DATABASE_URL", ""), "CMS_DATABASE_URL_FILE="+file)
	_, err := config.Load(environment)
	require.Error(t, err)
	assert.NotContains(t, err.Error(), file)
}
