package main

import (
	"os"
	"runtime"
	"runtime/debug"
)

// configureRuntime bounds API scheduler/cache overhead; worker defaults are independent.
func configureRuntime() {
	const (
		defaultProcessors = 1
		defaultGCPercent  = 25
	)

	if os.Getenv("GOMAXPROCS") == "" {
		runtime.GOMAXPROCS(defaultProcessors)
	}

	if os.Getenv("GOGC") == "" {
		debug.SetGCPercent(defaultGCPercent)
	}
}
