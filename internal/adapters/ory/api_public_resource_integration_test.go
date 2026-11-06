//go:build integration && resource

package ory_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

func TestAPIPublicResourceProbe(t *testing.T) {
	root, err := filepath.Abs("../../..")
	require.NoError(t, err)
	database := createFixtureDatabase(t)
	t.Chdir(root)

	report, runErr := load.RunProbe(t.Context(), database.apiURL)
	encoded, err := json.MarshalIndent(report, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile("docs/reports/p03-api-provision-resource.json",
		append(encoded, '\n'), fixturePermissions))
	assert.NoError(t, runErr)
	assert.True(t, report.Passed)
	assert.Equal(t, 1000, report.Warmup.Successful)
	assert.Equal(t, 6000, report.Measurement.Successful)
	assert.Zero(t, report.Warmup.Failures)
	assert.Zero(t, report.Measurement.Failures)
}
