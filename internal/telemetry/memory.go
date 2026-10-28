// Package telemetry exposes bounded, aggregate runtime observations without content or identifiers.
package telemetry

import (
	"runtime"
	"runtime/metrics"
)

// Memory is a point-in-time Go runtime snapshot; kernel RSS/peak must be measured separately.
type Memory struct {
	HeapAllocBytes    uint64 `json:"heapAllocBytes"`
	HeapInuseBytes    uint64 `json:"heapInuseBytes"`
	HeapSysBytes      uint64 `json:"heapSysBytes"`
	HeapReleasedBytes uint64 `json:"heapReleasedBytes"`
	StackInuseBytes   uint64 `json:"stackInuseBytes"`
	SysBytes          uint64 `json:"sysBytes"`
	RuntimeUsedBytes  uint64 `json:"runtimeUsedBytes"`
	TotalAllocBytes   uint64 `json:"totalAllocBytes"`
	GCCount           uint32 `json:"gcCount"`
	GCPauseTotalNS    uint64 `json:"gcPauseTotalNs"`
	Goroutines        int    `json:"goroutines"`
	MaxProcessors     int    `json:"gomaxprocs"`
	GCPercent         uint64 `json:"gogcPercent"`
	SoftLimitBytes    uint64 `json:"goMemoryLimitBytes"`
}

// CaptureMemory reads actual counters without forcing GC or changing runtime policy.
func CaptureMemory() Memory {
	var statistics runtime.MemStats

	runtime.ReadMemStats(&statistics)

	var samples [2]metrics.Sample

	samples[0].Name = "/gc/gogc:percent"
	samples[1].Name = "/gc/gomemlimit:bytes"
	metrics.Read(samples[:])

	return Memory{
		HeapAllocBytes: statistics.HeapAlloc, HeapInuseBytes: statistics.HeapInuse,
		HeapSysBytes: statistics.HeapSys, HeapReleasedBytes: statistics.HeapReleased,
		StackInuseBytes: statistics.StackInuse, SysBytes: statistics.Sys,
		RuntimeUsedBytes: statistics.Sys - statistics.HeapReleased, TotalAllocBytes: statistics.TotalAlloc,
		GCCount: statistics.NumGC, GCPauseTotalNS: statistics.PauseTotalNs,
		Goroutines: runtime.NumGoroutine(), MaxProcessors: runtime.GOMAXPROCS(0),
		GCPercent: samples[0].Value.Uint64(), SoftLimitBytes: samples[1].Value.Uint64(),
	}
}
