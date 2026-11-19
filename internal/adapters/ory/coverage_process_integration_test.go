//go:build integration

package ory_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIdentityWorkerProcessWithOwnedSchemaAndCoverage(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	_, workerURL := isolateProvisionCMS(t, fixture)
	process := startWorkerProcess(t, workerURL, fixture.adminURL)
	require.Eventually(t, func() bool { return process.logs.contains("worker.ready") },
		fixtureCleanupTimeout, fixturePollInterval)
	require.NoError(t, process.stop(t))

	counters := os.Getenv("CMS_TEST_COVERAGE_DIR")
	if counters != "" {
		pattern := fmt.Sprintf("covcounters.*.%d.*", process.command.Process.Pid)
		files, err := filepath.Glob(filepath.Join(counters, "cms-worker", pattern))

		require.NoError(t, err)
		require.Len(t, files, 1, "owned worker must flush its own counters on graceful exit")
	}
}
