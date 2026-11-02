package config_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

const (
	workerDatabaseKey    = "CMS_WORKER_DATABASE_URL"
	workerOriginKey      = "CMS_WORKER_ORY_ADMIN_ORIGIN"
	workerPrivateFixture = "worker-fixture-private"
	configEnvironmentKey = "CMS_ENV"
)

func workerEnvironment() []string {
	return []string{
		"CMS_ENV=production",
		"CMS_WORKER_DATABASE_URL=postgres://worker:worker-fixture-private@db.example.test/cms",
		"CMS_WORKER_ORY_ADMIN_ORIGIN=http://kratos-admin:4434",
	}
}

func workerSetting(key, value string) []string {
	environment := workerEnvironment()
	for index, entry := range environment {
		if strings.HasPrefix(entry, key+"=") {
			environment[index] = key + "=" + value

			return environment
		}
	}

	return append(environment, key+"="+value)
}

func TestWorkerConfigDefaultsAndRedaction(t *testing.T) {
	t.Parallel()

	value, err := config.LoadWorker(workerEnvironment())
	require.NoError(t, err)
	assert.Equal(t, config.Production, value.Environment)
	assert.Contains(t, value.DatabaseURL.Value(), workerPrivateFixture)
	assert.Equal(t, "http://kratos-admin:4434", value.OryAdminOrigin.Value())
	assert.EqualValues(t, 3000, value.Grant.Milliseconds())
	assert.Equal(t, 250*time.Millisecond, value.IdleWait)
	assert.Equal(t, time.Second, value.ErrorWait)
	assert.Equal(t, 3*time.Second, value.StorageTimeout)
	assert.Equal(t, 30*time.Second, value.ClaimTimeout)
	assert.Equal(t, 2*time.Second, value.OryTimeout)
	assert.Equal(t, 5*time.Second, value.StartupTimeout)
	rendered := fmt.Sprintf("%v / %#v", value, value)
	assert.NotContains(t, rendered, workerPrivateFixture)
	assert.NotContains(t, rendered, "kratos-admin")
}

func TestWorkerConfigRejectsBadPrivateInputs(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ key, value string }{
		{configEnvironmentKey, ""},
		{workerDatabaseKey, ""},
		{workerDatabaseKey, "postgres://db.example.test/cms"},
		{workerDatabaseKey, "postgres://worker@db.example.test/cms?options=role%3Dworker"},
		{workerDatabaseKey, "https://db.example.test/cms"},
		{workerDatabaseKey, "postgres://worker@db.example.test/cms?sslmode=disable&sslmode=require"},
		{workerDatabaseKey, "postgres://worker@db.example.test/cms?sslmode=%zz"},
		{workerOriginKey, "http://user@kratos-admin"},
		{workerOriginKey, "http://kratos-admin/admin"},
		{workerOriginKey, "http://kratos-admin?private=1"},
		{workerOriginKey, "http://KRATOS-admin"},
		{"CMS_WORKER_LEASE", "1ms"},
		{"CMS_WORKER_LEASE", "61s"},
		{"CMS_WORKER_IDLE_WAIT", "0s"},
		{"CMS_WORKER_ERROR_WAIT", "1ms"},
		{"CMS_WORKER_STORAGE_TIMEOUT", "6s"},
		{"CMS_WORKER_CLAIM_TIMEOUT", "121s"},
		{"CMS_WORKER_ORY_TIMEOUT", "1ns"},
		{"CMS_WORKER_STARTUP_TIMEOUT", "6s"},
		{"CMS_WORKER_UNKNOWN", workerPrivateFixture},
		{"CMS_DATABASE_URL", workerPrivateFixture},
		{"CMS_ORY_PUBLIC_ORIGIN", workerPrivateFixture},
	} {
		_, err := config.LoadWorker(workerSetting(test.key, test.value))
		require.Error(t, err)
		assert.NotContains(t, err.Error(), workerPrivateFixture)
	}

	_, err := config.LoadWorker(append(workerEnvironment(), "CMS_ENV=test"))
	require.Error(t, err)

	_, err = config.LoadWorker(append(workerEnvironment(), "CMS_WORKER_LEASE"))
	require.Error(t, err)
	_, err = config.LoadWorker([]string{
		"DATABASE_URL=postgres://db/cms", workerEnvironment()[0], workerEnvironment()[2],
	})
	require.Error(t, err)
	_, err = config.Load(append(configEnvironment(), "CMS_WORKER_DATABASE_URL=worker-fixture-private"))
	require.Error(t, err)
}

func TestWorkerConfigPrivateSecretFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "worker-dsn")
	secret := strings.TrimPrefix(workerEnvironment()[1], "CMS_WORKER_DATABASE_URL=")
	require.NoError(t, os.WriteFile(path, []byte(secret+"\n"), 0o600))
	environment := []string{workerEnvironment()[0], workerEnvironment()[2], "CMS_WORKER_DATABASE_URL_FILE=" + path}
	value, err := config.LoadWorker(environment)
	require.NoError(t, err)
	assert.Equal(t, secret, value.DatabaseURL.Value())

	_, err = config.LoadWorker(append(environment, workerEnvironment()[1]))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), secret)
	_, err = config.LoadWorker(append(environment[:2], "CMS_WORKER_DATABASE_URL_FILE="+path+".absent"))
	require.Error(t, err)
	assert.NotContains(t, err.Error(), path)
}

func TestWorkerConfigTLSAndExplicitSecretSources(t *testing.T) {
	t.Parallel()

	address := "postgres://worker@db.example.test/cms?sslmode=verify-full&sslrootcert=%2Fprivate%2Fca"
	value, err := config.LoadWorker(workerSetting(workerDatabaseKey, address))
	require.NoError(t, err)
	assert.Equal(t, address, value.DatabaseURL.Value())

	_, err = config.LoadWorker(append(workerEnvironment(), "CMS_WORKER_DATABASE_URL_FILE="))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "CMS_WORKER_DATABASE_URL_FILE")
}
