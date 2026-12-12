//go:build integration

package ory_test

import (
	"context"
	"crypto/rand"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	fixtureMigrationTimeout = 30 * time.Second
	fixtureProcessDeadline  = 2 * time.Minute
	fixtureStartupTimeout   = 15 * time.Second
	fixturePollInterval     = 20 * time.Millisecond
	fixtureCipherLength     = 32
	fixturePermissions      = 0o600
)

type oryFixture struct {
	publicURL string
	adminURL  string
	database  fixtureDatabase
	logs      *fixtureLogs
}

func startOryFixture(t *testing.T) *oryFixture {
	t.Helper()

	return startOryFixtureWithSchema(t, "")
}

func startOryFixtureWithSchema(t *testing.T, additionalSchema string, settings ...string) *oryFixture {
	t.Helper()

	return startOryFixtureProcess(t, additionalSchema, "", "", settings...)
}

func startOryFixtureProcess(
	t *testing.T, additionalSchema, smtpAddress, browserOrigin string, settings ...string,
) *oryFixture {
	t.Helper()

	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	directory := t.TempDir()
	prepareFixtureFiles(t, root, directory, additionalSchema, browserOrigin)

	database := createFixtureDatabase(t)

	publicAddress, adminAddress, releaseAddresses := fixtureAddresses(t)
	defer releaseAddresses()

	environment := fixtureEnvironment(t, database.oryURL, publicAddress, adminAddress)
	environment = append(environment, settings...)

	migrateFixture(t, directory, environment)

	processContext, cancelProcess := context.WithTimeout(context.WithoutCancel(t.Context()), fixtureProcessDeadline)
	t.Cleanup(cancelProcess)

	arguments := []string{"serve", "--sqa-opt-out", "--config", "kratos.json"}
	if smtpAddress != "" {
		arguments = append(arguments, "--watch-courier")
		environment = append(environment, "COURIER_SMTP_CONNECTION_URI=smtp://"+smtpAddress+"/?disable_starttls=true")
	}

	command := exec.CommandContext(processContext, "./kratos", arguments...)
	command.Dir, command.Env = directory, environment

	var logs fixtureLogs

	command.Stdout, command.Stderr = &logs, &logs

	releaseAddresses()
	require.NoError(t, command.Start())

	done := make(chan struct{})

	var waitError error

	go func() {
		waitError = command.Wait()

		close(done)
	}()

	t.Cleanup(func() { stopFixture(t, command, done, &waitError) })

	fixture := &oryFixture{
		publicURL: "http://" + publicAddress, adminURL: "http://" + adminAddress,
		database: database, logs: &logs,
	}

	ctx, cancel := context.WithTimeout(t.Context(), fixtureStartupTimeout)
	defer cancel()

	for fixture.probeReady(ctx) != nil {
		select {
		case <-done:
			t.Fatalf("Ory startup exited: %s", logs.startupDiagnostic(environment))
		case <-ctx.Done():
			t.Fatalf("Ory startup deadline: %s", logs.startupDiagnostic(environment))
		case <-time.After(fixturePollInterval):
		}
	}

	return fixture
}

func fixtureEnvironment(t *testing.T, dsn, publicAddress, adminAddress string) []string {
	t.Helper()

	_, publicPort, err := net.SplitHostPort(publicAddress)
	require.NoError(t, err)
	_, adminPort, err := net.SplitHostPort(adminAddress)
	require.NoError(t, err)

	cookieSecret := rand.Text() + rand.Text()
	cipherSecret := (rand.Text() + rand.Text())[:fixtureCipherLength]

	return []string{
		"DSN=" + dsn, "SECRETS_COOKIE=" + cookieSecret, "SECRETS_CIPHER=" + cipherSecret, "SQA_OPT_OUT=true",
		"SERVE_PUBLIC_HOST=127.0.0.1", "SERVE_PUBLIC_PORT=" + publicPort,
		"SERVE_ADMIN_HOST=127.0.0.1", "SERVE_ADMIN_PORT=" + adminPort,
		"SERVE_ADMIN_BASE_URL=http://" + adminAddress + "/",
		"COURIER_SMTP_CONNECTION_URI=smtp://127.0.0.1:1/?disable_starttls=true",
	}
}

func fixtureAddresses(t *testing.T) (string, string, func()) {
	t.Helper()

	var listen net.ListenConfig

	public, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	admin, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		require.NoError(t, public.Close())
	}

	require.NoError(t, err)

	publicAddress, adminAddress := public.Addr().String(), admin.Addr().String()

	var release sync.Once

	closeReservations := func() {
		release.Do(func() {
			assert.NoError(t, public.Close())
			assert.NoError(t, admin.Close())
		})
	}

	return publicAddress, adminAddress, closeReservations
}

func stopFixture(t *testing.T, command *exec.Cmd, done <-chan struct{}, waitError *error) {
	t.Helper()

	signalErr := command.Process.Signal(syscall.SIGTERM)
	if errors.Is(signalErr, os.ErrProcessDone) {
		signalErr = nil
	}

	timer := time.NewTimer(fixtureCleanupTimeout)
	defer timer.Stop()

	select {
	case <-done:
		assert.NoError(t, *waitError)
	case <-timer.C:
		require.NoError(t, command.Process.Kill())
		<-done
		assert.Fail(t, "owned Ory process missed shutdown deadline")
	}

	assert.NoError(t, signalErr)
}

func migrateFixture(t *testing.T, directory string, environment []string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), fixtureMigrationTimeout)
	defer cancel()

	command := exec.CommandContext(ctx, "./kratos", "migrate", "sql", "up", "-e", "--yes", "--config", "kratos.json")
	command.Dir, command.Env = directory, environment
	require.NoError(t, command.Run(), "owned isolated Ory database migration failed")
}
