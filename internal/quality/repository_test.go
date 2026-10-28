package quality_test

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/quality"
)

func TestLimitsRepositoryBoundaries(t *testing.T) {
	t.Parallel()

	body := []byte("package example\n" + strings.Repeat("\n", 400))
	file := &fstest.MapFile{Data: body, Mode: 0, ModTime: time.Time{}, Sys: nil}
	repository := fstest.MapFS{
		"cms/legacy.go": file, "admin/node_modules/dependency.go": file,
		"internal/example.go": file,
	}
	findings, err := quality.CheckRepository(repository)
	require.NoError(t, err)
	assert.Equal(t, []quality.Finding{{
		Path: "internal/example.go", Line: 1, Rule: quality.RuleFileLength, Actual: 401, Maximum: 400,
	}}, findings)
}

func TestLimitsRepositoryMalformedSource(t *testing.T) {
	t.Parallel()

	file := &fstest.MapFile{Data: []byte("package"), Mode: 0, ModTime: time.Time{}, Sys: nil}
	_, err := quality.CheckRepository(fstest.MapFS{"broken.go": file})
	require.Error(t, err)
	assert.ErrorContains(t, err, "broken.go")
}

func TestRepositorySourceLimits(t *testing.T) {
	t.Parallel()

	findings, err := quality.CheckRepository(os.DirFS("../.."))
	require.NoError(t, err)
	assert.Empty(t, findings)
}
