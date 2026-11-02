//go:build integration

package ory_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
	"github.com/RevoTale/cms-go/internal/telemetry"
)

type workerMemorySample struct {
	Kernel  load.ProcessMemory `json:"kernel"`
	Runtime telemetry.Memory   `json:"runtime"`
}

func observeWorkerMemory(t *testing.T, process *nativeWorkerProcess) workerMemorySample {
	t.Helper()

	prior := workerMemoryEvents(&process.logs)
	require.NoError(t, process.command.Process.Signal(syscall.SIGUSR1))

	var snapshots []telemetry.Memory

	require.Eventually(t, func() bool {
		snapshots = workerMemoryEvents(&process.logs)

		return len(snapshots) > len(prior)
	}, fixtureCleanupTimeout, fixturePollInterval)

	status, err := os.Open(fmt.Sprintf("/proc/%d/status", process.command.Process.Pid))

	require.NoError(t, err)

	defer func() { require.NoError(t, status.Close()) }()

	kernel, err := load.ParseProcessMemory(status)
	require.NoError(t, err)

	return workerMemorySample{Kernel: kernel, Runtime: snapshots[len(snapshots)-1]}
}

func workerMemoryEvents(logs *fixtureLogs) []telemetry.Memory {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()

	var result []telemetry.Memory

	for line := range bytes.SplitSeq(logs.data, []byte{'\n'}) {
		var event struct {
			Message  string           `json:"msg"`
			Snapshot telemetry.Memory `json:"snapshot"`
		}

		if json.Unmarshal(line, &event) == nil && event.Message == "worker.memory" {
			result = append(result, event.Snapshot)
		}
	}

	return result
}

func TestIdentityWorkerProcessMemorySignalIsPrivateObservation(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	fixture.lockLocalMappings(t)
	process := startWorkerProcess(t, privateWorkerFixtureURL(t), fixture.adminURL)
	waitWorkerReady(t, process)
	observation := observeWorkerMemory(t, process)
	require.Positive(t, observation.Kernel.PeakBytes)
	require.Positive(t, observation.Runtime.HeapAllocBytes)
	require.Positive(t, observation.Runtime.Goroutines)
	require.NoError(t, process.stop(t))
	require.False(t, process.logs.contains(fixture.database.apiURL))
}
