package telemetry_test

import (
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/telemetry"
)

func TestMemoryClassesAccountForRuntimeSystemBytes(t *testing.T) {
	t.Parallel()

	for range 5 {
		snapshot := telemetry.CaptureMemory()
		system := snapshot.HeapSysBytes + snapshot.StackSysBytes + snapshot.SpanSysBytes +
			snapshot.CacheSysBytes + snapshot.ProfileSysBytes + snapshot.GCSysBytes + snapshot.OtherSysBytes
		require.Equal(t, snapshot.SysBytes, system)
		require.Equal(t, snapshot.SysBytes-snapshot.HeapReleasedBytes, snapshot.RuntimeUsedBytes)
		require.LessOrEqual(t, snapshot.HeapInuseBytes, snapshot.HeapSysBytes)
		require.LessOrEqual(t, snapshot.StackInuseBytes, snapshot.StackSysBytes)
		require.LessOrEqual(t, snapshot.HeapReleasedBytes, snapshot.HeapSysBytes-snapshot.HeapInuseBytes)
	}
}

func TestMemoryObservationPreservesRuntimePolicy(t *testing.T) {
	t.Parallel()

	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)

	limit := debug.SetMemoryLimit(-1)
	processors := runtime.GOMAXPROCS(0)
	snapshot := telemetry.CaptureMemory()

	runtime.ReadMemStats(&after)

	require.Equal(t, before.NumForcedGC, snapshot.ForcedGCCount)
	require.Equal(t, before.NumForcedGC, after.NumForcedGC)
	require.EqualValues(t, limit, snapshot.SoftLimitBytes)
	require.Equal(t, processors, snapshot.MaxProcessors)
	require.Equal(t, runtime.MemProfileRate, snapshot.HeapProfileRate)
	require.Equal(t, limit, debug.SetMemoryLimit(-1))
	require.Equal(t, processors, runtime.GOMAXPROCS(0))
}
