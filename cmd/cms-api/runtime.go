package main

import (
	"os"
	"runtime"
	"runtime/debug"
)

// configureRuntime bounds API scheduler/cache overhead; worker defaults are independent.
func configureRuntime() {
	const (
		defaultProcessors  = 1
		defaultGCPercent   = 25
		defaultMemoryBytes = 9728 << 10
	)

	if os.Getenv("GOMAXPROCS") == "" {
		runtime.GOMAXPROCS(defaultProcessors)
	}

	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(defaultGCPercent)
	}

	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(defaultMemoryBytes)
	}
}
