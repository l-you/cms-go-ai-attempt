//go:build integration

package ory_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const fixtureExecutableMode = 0o700

func prepareFixtureFiles(t *testing.T, repository, directory, additionalSchema, browserOrigin string) {
	t.Helper()

	source, err := os.OpenRoot(repository)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, source.Close()) })

	destination, err := os.OpenRoot(directory)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, destination.Close()) })

	copyPinnedFixtureBinary(t, source, destination)

	configuration, err := source.ReadFile("deploy/ory/kratos.json")
	require.NoError(t, err)

	schemaURL := "file://" + filepath.Join(repository, "deploy/ory/identity.schema.json")

	configuration = []byte(strings.ReplaceAll(string(configuration),
		"file:///etc/cms/ory/identity.schema.json", schemaURL))
	if browserOrigin != "" {
		configuration = []byte(strings.ReplaceAll(string(configuration), "https://cms.example.test", browserOrigin))
	}

	if additionalSchema != "" {
		entry := struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}{ID: additionalSchema, URL: schemaURL}
		encoded, encodeErr := json.Marshal(entry)
		require.NoError(t, encodeErr)

		marker := "\"schemas\": ["
		require.Equal(t, 1, strings.Count(string(configuration), marker))
		configuration = []byte(strings.Replace(string(configuration), marker,
			marker+string(encoded)+",", 1))
		require.True(t, json.Valid(configuration))
	}

	require.NoError(t, destination.WriteFile("kratos.json", configuration, fixturePermissions))
}

func copyPinnedFixtureBinary(t *testing.T, source, destination *os.Root) {
	t.Helper()

	pin, err := source.ReadFile("tools/ory/" + runtime.GOOS + "-" + runtime.GOARCH + ".binary.sha256")
	require.NoError(t, err)

	fields := strings.Fields(string(pin))
	require.Len(t, fields, 2)
	require.Equal(t, "bin/kratos", fields[1])

	original, err := source.Open("bin/kratos")
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, original.Close()) })

	executable, err := destination.OpenFile("kratos", os.O_CREATE|os.O_WRONLY|os.O_EXCL, fixtureExecutableMode)
	require.NoError(t, err)

	digest := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(executable, digest), original)

	closeErr := executable.Close()

	require.NoError(t, copyErr)
	require.NoError(t, closeErr)
	require.Equal(t, fields[0], hex.EncodeToString(digest.Sum(nil)), "fixture executable must match its pin")
}
