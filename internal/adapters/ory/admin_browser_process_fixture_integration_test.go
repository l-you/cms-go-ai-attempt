//go:build integration && adminbrowser && s3integration

package ory_test

import (
	"io"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"
)

func startAdminBrowserProcess(t *testing.T, endpoint string, account fixtureAccount) (*exec.Cmd, io.WriteCloser) {
	t.Helper()

	command := exec.CommandContext(t.Context(), "node", "tools/frontend/check.ts", "admin-browser")
	command.Dir = "../../.."

	command.Env = append(os.Environ(), "CMS_TEST_BROWSER_ORIGIN="+endpoint,
		"CMS_TEST_BROWSER_EMAIL="+account.email, "CMS_TEST_BROWSER_PASSWORD="+account.password)

	input, err := command.StdinPipe()
	require.NoError(t, err)

	output, err := os.CreateTemp(t.TempDir(), "browser-*.log")
	require.NoError(t, err)

	command.Stdout, command.Stderr = output, output
	require.NoError(t, command.Start())

	t.Cleanup(func() {
		defer func() { _ = output.Close() }()

		_ = command.Process.Kill()
		_ = command.Wait()

		if t.Failed() {
			diagnostic, readErr := os.ReadFile(output.Name())
			require.NoError(t, readErr)
			t.Logf("Browser diagnostics: %s", diagnostic)
		}
	})

	return command, input
}
