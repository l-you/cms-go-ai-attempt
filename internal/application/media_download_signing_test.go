package application_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestMediaDownloadGrantRedactsBearerDiagnostics(t *testing.T) {
	t.Parallel()

	target := "https://objects.example.test/private?X-Amz-Signature=private-test-grant"
	deadline := time.Date(2026, time.November, 19, 12, 0, 0, 0, time.UTC)
	grant := application.NewMediaDownloadGET(target, deadline)
	require.Equal(t, target, grant.URL())
	require.Equal(t, deadline, grant.ExpiresAt)
	require.Equal(t, time.Minute, application.MediaDownloadLifetime)
	require.NotContains(t, fmt.Sprintf("%v %+v %#v", grant, grant, grant), "private-test-grant")
	encoded, err := json.Marshal(grant)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "private-test-grant")

	var logs bytes.Buffer

	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	logger.InfoContext(t.Context(), "download", "grant", grant)
	require.NotContains(t, logs.String(), "private-test-grant")
	require.NotContains(t, logs.String(), "X-Amz-Signature")
}
