package processcoverage_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"
)

const testEnvironment = "CMS_ENV=test"

func TestDisabledCoverageLeavesTheOwnedCommandUnchanged(t *testing.T) {
	t.Parallel()

	command := exec.CommandContext(t.Context(), "../../../bin/cms-worker", "media")
	command.Env = []string{testEnvironment}
	err := processcoverage.Configure(command, "../../..", "")

	require.NoError(t, err)
	require.Equal(t, "../../../bin/cms-worker", command.Path)
	require.Equal(t, []string{"../../../bin/cms-worker", "media"}, command.Args)
	require.Equal(t, []string{testEnvironment}, command.Env)
}

func TestEnabledCoverageSelectsSeparateBinaryAndOwnedCounterDirectory(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	counters := filepath.Join(root, "coverage", "native")
	command := exec.CommandContext(t.Context(), "../../../bin/cms-api")
	command.Env = []string{testEnvironment, "GOCOVERDIR=wrong"}
	err := processcoverage.Configure(command, root, counters)

	require.NoError(t, err)
	require.Equal(t, filepath.Join(root, "coverage", "bin", "cms-api"), command.Path)
	require.Equal(t, command.Path, command.Args[0])
	require.Equal(t, []string{testEnvironment, "GOCOVERDIR=" + filepath.Join(counters, "cms-api")}, command.Env)
	require.DirExists(t, filepath.Join(counters, "cms-api"))
}

func TestCoverageRejectsRelativeCountersAndUnrelatedExecutables(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	for _, test := range []struct{ executable, counters string }{
		{"cms-api", "relative"}, {"kratos", root},
	} {
		command := exec.CommandContext(t.Context(), "./cms-api")
		command.Path = test.executable
		err := processcoverage.Configure(command, root, test.counters)

		require.Error(t, err)
		require.Equal(t, test.executable, command.Path)
	}
}
