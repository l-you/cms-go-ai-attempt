// Package telemetry exposes bounded, aggregate runtime observations without content or identifiers.
package telemetry

import (
	"runtime"
	"runtime/metrics"
)

// Memory combines one system-class snapshot with adjacent GC metrics.
// Last-GC live bytes can describe a different cycle; kernel RSS/peak is separate.
type Memory struct {
	HeapAllocBytes     uint64 `json:"heapAllocBytes"`
	HeapInuseBytes     uint64 `json:"heapInuseBytes"`
	HeapSysBytes       uint64 `json:"heapSysBytes"`
	HeapReleasedBytes  uint64 `json:"heapReleasedBytes"`
	StackInuseBytes    uint64 `json:"stackInuseBytes"`
	StackSysBytes      uint64 `json:"stackSysBytes"`
	SpanSysBytes       uint64 `json:"spanSysBytes"`
	CacheSysBytes      uint64 `json:"cacheSysBytes"`
	ProfileSysBytes    uint64 `json:"profileSysBytes"`
	HeapProfileRate    int    `json:"heapProfileRate"`
	GCSysBytes         uint64 `json:"gcSysBytes"`
	OtherSysBytes      uint64 `json:"otherSysBytes"`
	HeapLiveBytes      uint64 `json:"heapLiveBytes"`
	GCLimiterLastCycle uint64 `json:"gcLimiterLastCycle"`
	SysBytes           uint64 `json:"sysBytes"`
	RuntimeUsedBytes   uint64 `json:"runtimeUsedBytes"`
	TotalAllocBytes    uint64 `json:"totalAllocBytes"`
	GCCount            uint32 `json:"gcCount"`
	ForcedGCCount      uint32 `json:"forcedGcCount"`
	GCPauseTotalNS     uint64 `json:"gcPauseTotalNs"`
	Goroutines         int    `json:"goroutines"`
	MaxProcessors      int    `json:"gomaxprocs"`
	GCPercent          uint64 `json:"gogcPercent"`
	SoftLimitBytes     uint64 `json:"goMemoryLimitBytes"`
}

// CaptureMemory reads actual counters without forcing GC or changing runtime policy.
func CaptureMemory() Memory {
	var statistics runtime.MemStats

	runtime.ReadMemStats(&statistics)

	var samples [4]metrics.Sample

	samples[0].Name = "/gc/gogc:percent"
	samples[1].Name = "/gc/gomemlimit:bytes"
	samples[2].Name = "/gc/heap/live:bytes"
	samples[3].Name = "/gc/limiter/last-enabled:gc-cycle"
	metrics.Read(samples[:])

	return Memory{
		HeapAllocBytes: statistics.HeapAlloc, HeapInuseBytes: statistics.HeapInuse,
		HeapSysBytes: statistics.HeapSys, HeapReleasedBytes: statistics.HeapReleased,
		StackInuseBytes: statistics.StackInuse, StackSysBytes: statistics.StackSys,
		SpanSysBytes: statistics.MSpanSys, CacheSysBytes: statistics.MCacheSys,
		ProfileSysBytes: statistics.BuckHashSys, HeapProfileRate: runtime.MemProfileRate,
		GCSysBytes: statistics.GCSys, OtherSysBytes: statistics.OtherSys,
		HeapLiveBytes: samples[2].Value.Uint64(), GCLimiterLastCycle: samples[3].Value.Uint64(),
		SysBytes:         statistics.Sys,
		RuntimeUsedBytes: statistics.Sys - statistics.HeapReleased, TotalAllocBytes: statistics.TotalAlloc,
		GCCount: statistics.NumGC, ForcedGCCount: statistics.NumForcedGC, GCPauseTotalNS: statistics.PauseTotalNs,
		Goroutines: runtime.NumGoroutine(), MaxProcessors: runtime.GOMAXPROCS(0),
		GCPercent: samples[0].Value.Uint64(), SoftLimitBytes: samples[1].Value.Uint64(),
	}
}
