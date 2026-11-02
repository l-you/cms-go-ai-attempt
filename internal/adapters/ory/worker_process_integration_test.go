//go:build integration

package ory_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityWorkerProcessRunsAndJoinsOnSignal(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	address := privateWorkerFixtureURL(t)
	process := startWorkerProcess(t, address, fixture.adminURL)
	require.Eventually(t, func() bool { return process.logs.contains("worker.ready") },
		fixtureCleanupTimeout, fixturePollInterval)

	work := queuePollProvision(t, fixture)
	waitPollState(t, fixture, work.id, jobs.Succeeded)
	assertPollProvisioned(t, fixture, work, 1)

	remote, found, err := directNativeOutcomeDirectory(t, fixture).Find(
		t.Context(), work.input.CommandID, work.input.Email)
	require.NoError(t, err)
	require.True(t, found)
	_, err = fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET active = false WHERE ory_identity_id = $1", remote.String())
	require.NoError(t, err)
	disable := queuePollDeactivation(t, fixture, remote.String())
	waitPollState(t, fixture, disable, jobs.Succeeded)
	require.NoError(t, process.stop(t))
	assert.True(t, process.logs.contains("worker.stopped"))
	assert.False(t, process.logs.contains(work.input.Email.String()))
	assert.False(t, process.logs.contains(address))

	parsed, err := url.Parse(address)
	require.NoError(t, err)

	var active int

	err = fixture.database.admin.QueryRow(t.Context(),
		"SELECT count(*) FROM pg_stat_activity WHERE usename = $1", parsed.User.Username()).Scan(&active)
	require.NoError(t, err)
	assert.Zero(t, active, "process exit must close both owned connections")
}

func TestIdentityWorkerProcessRejectsOwnerWithoutProviderWork(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)

	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		writer.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	process := startWorkerProcess(t, os.Getenv("CMS_TEST_DATABASE_URL"), server.URL)
	require.Eventually(t, func() bool {
		select {
		case <-process.done:
			return true
		default:
			return false
		}
	}, fixtureCleanupTimeout, fixturePollInterval)
	require.Error(t, process.waitError)
	assert.True(t, process.logs.contains("worker.failed"))
	assert.False(t, process.logs.contains("worker.ready"))
	assert.Zero(t, requests.Load())
	assert.False(t, process.logs.contains(os.Getenv("CMS_TEST_DATABASE_URL")))
	assert.False(t, process.logs.contains(database.apiURL))
}

func TestIdentityWorkerProcessRejectsAPIAndMalformedConfiguration(t *testing.T) {
	t.Parallel()

	database := createFixtureDatabase(t)

	workerURL := privateWorkerFixtureURL(t)

	for _, test := range []struct{ name, address, origin, event string }{
		{"API role", database.apiURL, "http://127.0.0.1:1", "worker.failed"},
		{"invalid database", "https://private-fixture.invalid", "http://127.0.0.1:1", "worker.configuration_failed"},
		{"invalid origin", workerURL, "http://private-fixture.invalid/admin", "worker.configuration_failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			process := startWorkerProcess(t, test.address, test.origin)
			require.Eventually(t, func() bool {
				select {
				case <-process.done:
					return true
				default:
					return false
				}
			}, fixtureCleanupTimeout, fixturePollInterval)
			require.Error(t, process.waitError)
			assert.True(t, process.logs.contains(test.event))
			assert.False(t, process.logs.contains("worker.ready"))
			assert.False(t, process.logs.contains(test.address))
			assert.False(t, process.logs.contains(test.origin))
		})
	}
}
