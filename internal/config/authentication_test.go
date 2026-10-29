package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

const (
	publicOriginKey = "CMS_PUBLIC_ORIGIN"
	oryOriginKey    = "CMS_ORY_PUBLIC_ORIGIN"
	oryTimeoutKey   = "CMS_ORY_TIMEOUT"
)

func TestAuthenticationConfigRequiresCanonicalPairedOrigins(t *testing.T) {
	t.Parallel()

	tests := []struct{ key, value string }{
		{key: publicOriginKey, value: ""},
		{key: publicOriginKey, value: "https://foreign.example.test"},
		{key: publicOriginKey, value: "https://cms.example.test/"},
		{key: publicOriginKey, value: "https://CMS.example.test"},
		{key: publicOriginKey, value: "https://cms.example.test:443"},
		{key: publicOriginKey, value: "https://cms.example.test."},
		{key: publicOriginKey, value: "https://secret@cms.example.test"},
		{key: oryOriginKey, value: ""},
		{key: oryOriginKey, value: "http://ory:4433/auth"},
		{key: oryOriginKey, value: "http://ory:4433?secret=1"},
		{key: oryOriginKey, value: "http://ory:4433#secret"},
		{key: oryOriginKey, value: "http://ory:04433"},
		{key: oryOriginKey, value: "http://ory:0"},
		{key: oryOriginKey, value: "http://ory:70000"},
		{key: oryOriginKey, value: "http://-ory:4433"},
		{key: oryOriginKey, value: "http://ory_:4433"},
		{key: oryOriginKey, value: "https://cms.example.test"},
		{key: oryTimeoutKey, value: "0s"},
		{key: oryTimeoutKey, value: "-1s"},
		{key: oryTimeoutKey, value: "6s"},
		{key: oryTimeoutKey, value: "secret"},
		{key: "CMS_ORY_ADMIN_ORIGIN", value: "http://private:4434"},
	}

	for _, test := range tests {
		t.Run(test.key+" "+test.value, func(t *testing.T) {
			t.Parallel()

			_, err := config.Load(withConfig(test.key, test.value))
			require.Error(t, err)
			assert.NotContains(t, err.Error(), "secret")
			assert.NotContains(t, err.Error(), "private:4434")
		})
	}
}

func TestAuthenticationConfigDefaultsAndExplicitTimeout(t *testing.T) {
	t.Parallel()

	value, err := config.Load(configEnvironment())
	require.NoError(t, err)
	assert.Equal(t, "https://cms.example.test", value.Authentication.PublicOrigin)
	assert.Equal(t, "http://ory:4433", value.Authentication.OryPublicOrigin)
	assert.Equal(t, 2*time.Second, value.Authentication.Timeout)

	for _, timeout := range []string{"1ns", "5s"} {
		value, err = config.Load(withConfig(oryTimeoutKey, timeout))
		require.NoError(t, err)

		expected, parseErr := time.ParseDuration(timeout)
		require.NoError(t, parseErr)
		assert.Equal(t, expected, value.Authentication.Timeout)
	}
}

func TestAuthenticationConfigLocalHTTPIsExplicitAndLoopbackOnly(t *testing.T) {
	t.Parallel()

	for _, origin := range []string{"http://localhost:8080", "http://127.0.0.1:8080", "http://[::1]:8080"} {
		environment := withConfig("CMS_ENV", "test")
		environment = replaceEnvironment(environment, publicOriginKey, origin)
		environment = replaceEnvironment(environment, "CMS_ALLOWED_ORIGINS", origin)
		_, err := config.Load(environment)
		require.NoError(t, err)
	}

	environment := withConfig("CMS_ENV", "test")
	environment = replaceEnvironment(environment, publicOriginKey, "http://cms.example.test")
	environment = replaceEnvironment(environment, "CMS_ALLOWED_ORIGINS", "http://cms.example.test")
	_, err := config.Load(environment)
	require.Error(t, err)
}

func replaceEnvironment(environment []string, key, value string) []string {
	result := make([]string, 0, len(environment))

	for _, entry := range environment {
		if len(entry) > len(key) && entry[:len(key)+1] == key+"=" {
			result = append(result, key+"="+value)
		} else {
			result = append(result, entry)
		}
	}

	return result
}

func TestAuthenticationConfigRejectsBrowserNumericHostNormalization(t *testing.T) {
	t.Parallel()

	for _, origin := range []string{
		"https://127.1", "https://0177.0.0.1", "https://2130706433", "https://0x7f000001",
		"https://0x", "https://127.0.0x0.1", "https://example.42",
		"https://[::ffff:127.0.0.1]", "https://[::ffff:7f00:1]",
	} {
		t.Run(origin, func(t *testing.T) {
			t.Parallel()

			environment := withConfig(publicOriginKey, origin)
			environment = replaceEnvironment(environment, "CMS_ALLOWED_ORIGINS", origin)
			_, err := config.Load(environment)
			require.Error(t, err)
		})
	}
}
