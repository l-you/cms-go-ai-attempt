//go:build integration

package ory_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"
)

const fixtureProductionEnvironment = "CMS_ENV=production"

type nativeWorkerProcess struct {
	command   *exec.Cmd
	logs      fixtureLogs
	done      chan struct{}
	waitError error
}

func startWorkerProcess(t *testing.T, address, origin string, settings ...string) *nativeWorkerProcess {
	t.Helper()

	environment := make([]string, 0, 5+len(settings))
	environment = append(environment,
		fixtureProductionEnvironment, "CMS_WORKER_DATABASE_URL="+address,
		"CMS_WORKER_ORY_ADMIN_ORIGIN="+origin, "CMS_WORKER_IDLE_WAIT=20ms", "CMS_WORKER_ERROR_WAIT=40ms",
	)

	environment = append(environment, settings...)

	return startWorkerProcessEnvironment(t, environment)
}

func startWorkerProcessEnvironment(t *testing.T, environment []string) *nativeWorkerProcess {
	t.Helper()

	return startWorkerProcessMode(t, environment, false)
}

func startWorkerProcessMode(t *testing.T, environment []string, retention bool) *nativeWorkerProcess {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), fixtureProcessDeadline)
	t.Cleanup(cancel)

	var process nativeWorkerProcess

	process.command = exec.CommandContext(ctx, "../../../bin/cms-worker")
	if retention {
		process.command = exec.CommandContext(ctx, "../../../bin/cms-worker", "retention")
	}

	process.done = make(chan struct{})

	process.command.Env = environment

	if password, present := os.LookupEnv("PGPASSWORD"); present {
		process.command.Env = append(process.command.Env, "PGPASSWORD="+password)
	}

	process.command.Stdout, process.command.Stderr = &process.logs, &process.logs

	require.NoError(t, processcoverage.Configure(process.command, "../../..", os.Getenv("CMS_TEST_COVERAGE_DIR")))

	require.NoError(t, process.command.Start())

	go func() {
		process.waitError = process.command.Wait()
		close(process.done)
	}()

	t.Cleanup(func() { _ = process.stop(t) })

	return &process
}

func (process *nativeWorkerProcess) stop(t *testing.T) error {
	t.Helper()

	select {
	case <-process.done:
		return process.waitError
	default:
	}

	err := process.command.Process.Signal(syscall.SIGTERM)
	if !errors.Is(err, os.ErrProcessDone) {
		require.NoError(t, err)
	}

	select {
	case <-process.done:
		return process.waitError
	case <-time.After(fixtureCleanupTimeout):
		require.NoError(t, process.command.Process.Kill())
		<-process.done
		t.Fatal("owned identity worker did not join before cleanup")

		return process.waitError
	}
}
