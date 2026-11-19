//go:build integration

package postgres_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"
)

func TestAPIProcess(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	directory := buildAPI(t, root)
	role := newAPIRoleFixture(t)

	var listen net.ListenConfig

	reservation, err := listen.Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	address := reservation.Addr().String()
	require.NoError(t, reservation.Close())

	processContext, cancelProcess := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancelProcess)

	command := exec.CommandContext(processContext, "./cms-api")
	command.WaitDelay = time.Second
	command.Dir = directory
	command.Env = apiEnvironment(role.address, address)

	require.NoError(t, processcoverage.Configure(command, root, os.Getenv("CMS_TEST_COVERAGE_DIR")))

	logs := apiLogs{mutex: sync.Mutex{}, data: nil, memory: make(chan struct{}, 1)}

	command.Stdout = &logs
	command.Stderr = &logs
	require.NoError(t, command.Start())
	t.Cleanup(func() {
		if command.ProcessState == nil {
			killErr := command.Process.Kill()
			if !errors.Is(killErr, os.ErrProcessDone) {
				assert.NoError(t, killErr)
			}

			waitErr := command.Wait()
			_, expectedExit := errors.AsType[*exec.ExitError](waitErr)
			assert.True(t, waitErr == nil || expectedExit)
		}
	})

	const (
		startupDeadline = 5 * time.Second
		pollInterval    = 10 * time.Millisecond
	)

	assert.Eventually(t, func() bool {
		status, _, err := apiRequest(t.Context(), "http://"+address+"/health/ready", "")

		return err == nil && status == http.StatusOK
	}, startupDeadline, pollInterval)

	status, body, err := apiRequest(t.Context(), "http://"+address+"/graphql", `{"query":"{publicLocales{code}}"}`)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Contains(t, body, `"code":"EN_US"`)
	authToken := assertMountedAPIAuthentication(t, address)

	require.NoError(t, command.Process.Signal(syscall.SIGUSR1))

	select {
	case <-logs.memory:
	case <-time.After(time.Second):
		t.Fatal("owned API process did not emit its private memory snapshot")
	}

	require.NoError(t, command.Process.Signal(syscall.SIGTERM))
	require.NoError(t, command.Wait())
	assert.NotContains(t, logs.String(), role.address)
	assert.Contains(t, logs.String(), "api.listening")
	assert.NotContains(t, logs.String(), authToken)
	assertMemorySnapshot(t, logs.String())
}

func TestAPIRefusesUnknownSchema(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	directory := buildAPI(t, root)

	databaseURL := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NotEmpty(t, databaseURL)
	parsed, err := url.Parse(databaseURL)
	require.NoError(t, err)

	parsed.Path = "/atlas_dev"
	processContext, cancelProcess := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancelProcess)

	command := exec.CommandContext(processContext, "./cms-api")
	command.WaitDelay = time.Second
	command.Dir = directory
	command.Env = apiEnvironment(parsed.String(), "127.0.0.1:18081")

	require.NoError(t, processcoverage.Configure(command, root, os.Getenv("CMS_TEST_COVERAGE_DIR")))
	output, err := command.CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(output), "verify API schema")
	assert.NotContains(t, string(output), "api.listening")
	assert.NotContains(t, string(output), parsed.String())
}

func buildAPI(t *testing.T, root string) string {
	t.Helper()

	if os.Getenv("CMS_TEST_COVERAGE_DIR") != "" {
		return filepath.Join(root, "coverage", "bin")
	}

	directory := t.TempDir()
	filesystem, err := os.OpenRoot(directory)
	require.NoError(t, err)

	defer func() { assert.NoError(t, filesystem.Close()) }()

	executable, err := filesystem.OpenFile("cms-api", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o700)
	require.NoError(t, err)

	defer func() { assert.NoError(t, executable.Close()) }()

	buildContext, cancelBuild := context.WithTimeout(t.Context(), time.Minute)
	defer cancelBuild()

	build := exec.CommandContext(buildContext, "go", "build", "-trimpath", "-ldflags=-s -w",
		"-o", "/dev/stdout", "./cmd/cms-api")
	build.WaitDelay = time.Second
	build.Dir = root

	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	build.Stdout = executable

	var diagnostics bytes.Buffer

	build.Stderr = &diagnostics
	err = build.Run()
	require.NoError(t, err, "%s", diagnostics.String())

	return directory
}

func apiEnvironment(databaseURL, address string) []string {
	values := make([]string, 0)

	for _, value := range os.Environ() {
		if !strings.HasPrefix(value, "CMS_") {
			values = append(values, value)
		}
	}

	return append(values, "CMS_ENV=production", "CMS_LISTEN="+address, "CMS_DATABASE_URL="+databaseURL,
		"CMS_ALLOWED_ORIGINS=https://cms.example.test",
		"CMS_PUBLIC_ORIGIN=https://cms.example.test", "CMS_ORY_PUBLIC_ORIGIN=http://127.0.0.1:1")
}

func apiRequest(parent context.Context, url, body string) (int, string, error) {
	return apiCredentialRequest(parent, url, body, "")
}

func apiCredentialRequest(parent context.Context, url, body, token string) (int, string, error) {
	const deadline = time.Second

	ctx, cancel := context.WithTimeout(parent, deadline)
	defer cancel()

	method := http.MethodGet
	if body != "" {
		method = http.MethodPost
	}

	request, err := http.NewRequestWithContext(ctx, method, url, strings.NewReader(body))
	if err != nil {
		return 0, "", fmt.Errorf("create API request: %w", err)
	}

	request.Header.Set("Content-Type", "application/json")

	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}

	var client http.Client

	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }

	response, err := client.Do(request)
	if err != nil {
		return 0, "", fmt.Errorf("perform API request: %w", err)
	}

	data, readErr := io.ReadAll(response.Body)

	closeErr := response.Body.Close()
	if readErr != nil || closeErr != nil {
		return 0, "", fmt.Errorf("read API response: %w", errors.Join(readErr, closeErr))
	}

	return response.StatusCode, string(data), nil
}

func TestAPIRefusesPrivilegedDatabaseRole(t *testing.T) {
	t.Parallel()

	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	directory := buildAPI(t, root)
	database := newAcceptanceDatabaseFixture(t)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	command := exec.CommandContext(ctx, "./cms-api")
	command.WaitDelay = time.Second
	command.Dir = directory

	var listen net.ListenConfig

	reservation, err := listen.Listen(ctx, "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	address := reservation.Addr().String()
	require.NoError(t, reservation.Close())

	command.Env = apiEnvironment(database.address, address)

	require.NoError(t, processcoverage.Configure(command, root, os.Getenv("CMS_TEST_COVERAGE_DIR")))
	output, err := command.CombinedOutput()
	require.Error(t, err)
	assert.Contains(t, string(output), "database API role is not ready")
	assert.NotContains(t, string(output), "api.listening")
	assert.NotContains(t, string(output), database.address)
}
