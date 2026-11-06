package load_test

import (
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestProcessMemory(t *testing.T) {
	t.Parallel()

	result, err := load.ParseProcessMemory(strings.NewReader("Name:\tcms-api\nVmHWM:\t16384 kB\nVmRSS:\t8192 kB\n"))
	require.NoError(t, err)
	assert.EqualValues(t, 16*1024*1024, result.PeakBytes)
	assert.EqualValues(t, 8*1024*1024, result.RSSBytes)
}

func TestProcessMemoryRejectsMalformed(t *testing.T) {
	t.Parallel()

	for _, source := range []string{
		"", "VmRSS: 1 kB\n", "VmHWM: 1 kB\n", "VmHWM: -1 kB\nVmRSS: 1 kB\n",
		"VmHWM: 20 MB\nVmRSS: 10 kB\n", "VmHWM: 10 kB\nVmRSS: 20 kB\n",
		"VmHWM: 18446744073709551615 kB\nVmRSS: 1 kB\n",
		"VmHWM: 2 kB\nVmRSS: 1 kB\nVmRSS: 2 kB\n", "VmHWM: 0 kB\nVmRSS: 0 kB\n",
	} {
		_, err := load.ParseProcessMemory(strings.NewReader(source))
		require.Error(t, err)
	}
}

func TestProcessMemoryReadFailure(t *testing.T) {
	t.Parallel()

	failure := io.ErrUnexpectedEOF
	_, err := load.ParseProcessMemory(iotest.ErrReader(failure))
	require.ErrorIs(t, err, failure)

	for _, source := range []string{
		"VmHWM: 2 kB\nVmHWM: 2 kB\nVmRSS: 1 kB\n",
		"VmHWM: 2\nVmRSS: 1 kB\n",
	} {
		_, err = load.ParseProcessMemory(strings.NewReader(source))
		require.Error(t, err)
	}
}

func TestAPIPeakGateBoundary(t *testing.T) {
	t.Parallel()

	const limit = 16 * 1024 * 1024

	require.NoError(t, load.ValidateAPIPeak(load.ProcessMemory{PeakBytes: limit, RSSBytes: limit}))
	require.Error(t, load.ValidateAPIPeak(load.ProcessMemory{PeakBytes: limit + 1, RSSBytes: limit}))
	require.Error(t, load.ValidateAPIPeak(load.ProcessMemory{PeakBytes: 0, RSSBytes: 0}))
	require.Error(t, load.ValidateAPIPeak(load.ProcessMemory{PeakBytes: limit, RSSBytes: limit + 1}))
}

func TestAPIPeakRejectsEarlierOvershoot(t *testing.T) {
	t.Parallel()

	const limit = 16 * 1024 * 1024

	final := load.ProcessMemory{PeakBytes: limit, RSSBytes: limit}
	warm := load.ProcessMemory{PeakBytes: limit + 1, RSSBytes: limit}
	require.Error(t, load.ValidateAPIPeak(final, warm, final))
	require.NoError(t, load.ValidateAPIPeak(final, final, final))
	require.Error(t, load.ValidateAPIPeak())
}
