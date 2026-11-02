package config_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

func TestConfigProductionDefaults(t *testing.T) {
	t.Parallel()

	value, err := config.Load(configEnvironment())
	require.NoError(t, err)
	assert.Equal(t, config.Production, value.Environment)
	assert.Equal(t, ":8080", value.ListenAddress)
	assert.EqualValues(t, 4, value.PoolMaxConnections)
	assert.Equal(t, []string{"https://cms.example.test"}, value.AllowedOrigins)
	assert.Equal(t, 256*1024, value.Limits.BodyBytes)
	assert.Equal(t, 12, value.Limits.Depth)
	assert.Equal(t, 20, value.Limits.Aliases)
	assert.Equal(t, 20, value.Limits.RootFields)
	assert.Equal(t, 600, value.Limits.Complexity)
	assert.Equal(t, 20, value.Limits.VariableDepth)
	assert.Equal(t, 10*time.Second, value.Limits.ReadTimeout)
	assert.Equal(t, 15*time.Second, value.Limits.WriteTimeout)
}

func TestConfigFailsClosed(t *testing.T) {
	t.Parallel()

	const (
		listenKey   = "CMS_LISTEN"
		databaseKey = "CMS_DATABASE_URL"
		originsKey  = "CMS_ALLOWED_ORIGINS"
		poolKey     = "CMS_DB_MAX_CONNS"
		secretText  = "secret"
	)

	tests := []struct {
		name string
		key  string
		text string
	}{
		{name: "missing environment", key: configEnvironmentKey, text: ""},
		{name: "unknown environment", key: configEnvironmentKey, text: "prod"},
		{name: "missing address", key: listenKey, text: ""},
		{name: "unknown address", key: listenKey, text: "localhost:8080"},
		{name: "zero port", key: listenKey, text: ":0"},
		{name: "invalid port", key: listenKey, text: ":70000"},
		{name: "missing database", key: databaseKey, text: ""},
		{name: "database scheme", key: databaseKey, text: "https://db.test/cms"},
		{name: "database host", key: databaseKey, text: "postgres:///cms"},
		{name: "database name", key: databaseKey, text: "postgres://db.test/"},
		{name: "database fragment", key: databaseKey, text: "postgres://db.test/cms#secret"},
		{name: "missing origins", key: originsKey, text: ""},
		{name: "insecure production", key: originsKey, text: "http://cms.example.test"},
		{name: "origin wildcard", key: originsKey, text: "https://*.example.test"},
		{name: "origin path", key: originsKey, text: "https://cms.example.test/admin"},
		{name: "origin user", key: originsKey, text: "https://secret@cms.example.test"},
		{name: "origin query", key: originsKey, text: "https://cms.example.test?secret=1"},
		{name: "origin empty member", key: originsKey, text: "https://cms.example.test,"},
		{name: "zero pool", key: poolKey, text: "0"},
		{name: "oversized pool", key: poolKey, text: "21"},
		{name: "pool text", key: poolKey, text: secretText},
		{name: "unknown key", key: "CMS_UNKNOWN", text: secretText},
		{name: "zero body", key: "CMS_GRAPHQL_BODY_BYTES", text: "0"},
		{name: "negative depth", key: "CMS_GRAPHQL_DEPTH", text: "-1"},
		{name: "complexity text", key: "CMS_GRAPHQL_COMPLEXITY", text: secretText},
		{name: "zero deadline", key: "CMS_READ_TIMEOUT", text: "0s"},
		{name: "unbounded deadline", key: "CMS_WRITE_TIMEOUT", text: "2m"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			_, err := config.Load(withConfig(test.key, test.text))
			require.Error(t, err)
			assert.NotContains(t, err.Error(), secretText)
		})
	}
}

func TestConfigOverridesAndDevelopment(t *testing.T) {
	t.Parallel()

	environment := withConfig(configEnvironmentKey, "development")
	environment = append(environment, "CMS_GRAPHQL_BODY_BYTES=1024", "CMS_GRAPHQL_DEPTH=8")
	environment = append(environment, "CMS_GRAPHQL_ALIASES=3", "CMS_GRAPHQL_ROOT_FIELDS=4")
	environment = append(environment, "CMS_GRAPHQL_COMPLEXITY=100", "CMS_GRAPHQL_VARIABLE_DEPTH=5")
	environment = append(environment, "CMS_READ_TIMEOUT=2s", "CMS_WRITE_TIMEOUT=3s", "PATH=/bin")
	value, err := config.Load(environment)
	require.NoError(t, err)
	assert.Equal(t, config.Development, value.Environment)
	assert.Equal(t, 1024, value.Limits.BodyBytes)
	assert.Equal(t, 8, value.Limits.Depth)
	assert.Equal(t, 3, value.Limits.Aliases)
	assert.Equal(t, 4, value.Limits.RootFields)
	assert.Equal(t, 100, value.Limits.Complexity)
	assert.Equal(t, 5, value.Limits.VariableDepth)
	assert.Equal(t, 2*time.Second, value.Limits.ReadTimeout)
	assert.Equal(t, 3*time.Second, value.Limits.WriteTimeout)

	_, err = config.Load(append(configEnvironment(), "CMS_ENV=production"))
	require.Error(t, err, "duplicate owned keys must fail")
}

func TestConfigSecretFileAndRedaction(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), "database-url")
	parsed, err := url.Parse("postgres://db.test/cms")
	require.NoError(t, err)

	parsed.User = url.UserPassword("fixture", "secret")
	databaseURL := parsed.String()
	require.NoError(t, os.WriteFile(file, []byte(databaseURL+"\n"), 0o600))

	environment := withConfig("CMS_DATABASE_URL", "")
	environment = append(environment, "CMS_DATABASE_URL_FILE="+file)
	value, err := config.Load(environment)
	require.NoError(t, err)
	assert.Equal(t, databaseURL, value.DatabaseURL.Value())
	assert.NotContains(t, fmt.Sprintf("%+v %#v", value, value), "secret")
	assert.NotContains(t, fmt.Sprintf("%+v %#v", value.DatabaseURL, value.DatabaseURL), "secret")

	_, err = config.Load(append(configEnvironment(), "CMS_DATABASE_URL_FILE="+file))
	require.Error(t, err, "ambiguous direct/file secrets must fail")
	_, err = config.Load(append(environment[:len(environment)-1], "CMS_DATABASE_URL_FILE="+file+"secret"))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), file)
	assert.NotContains(t, err.Error(), "secret")
}

func configEnvironment() []string {
	return []string{
		"CMS_ENV=production",
		"CMS_LISTEN=:8080",
		"CMS_DATABASE_URL=postgres://user:secret@db.test/cms",
		"CMS_ALLOWED_ORIGINS=https://cms.example.test",
		"CMS_PUBLIC_ORIGIN=https://cms.example.test",
		"CMS_ORY_PUBLIC_ORIGIN=http://ory:4433",
	}
}

func withConfig(key, value string) []string {
	environment := make([]string, 0)

	for _, entry := range configEnvironment() {
		if !strings.HasPrefix(entry, key+"=") {
			environment = append(environment, entry)
		}
	}

	return append(environment, key+"="+value)
}
