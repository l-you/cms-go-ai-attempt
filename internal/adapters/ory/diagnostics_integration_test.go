//go:build integration

package ory_test

import (
	"crypto/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartupDiagnosticRedactsPasswordComponents(t *testing.T) {
	t.Parallel()

	secret := rand.Text()
	dsn := "postgres://fixture:" + secret + "@postgres:5432/fixture"

	var logs fixtureLogs

	_, err := logs.Write([]byte("dsn=" + dsn + " password=" + secret))
	require.NoError(t, err)

	result := logs.startupDiagnostic([]string{"DSN=" + dsn})
	containsSecret := strings.Contains(result, secret)
	assert.False(t, containsSecret, "diagnostic must redact a split password")

	containsDSN := strings.Contains(result, dsn)
	assert.False(t, containsDSN, "diagnostic must redact the DSN")
}
