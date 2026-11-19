//go:build s3integration

// Package rustfs runs the checksum-pinned S3 server for integration tests.
package rustfs

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"os/exec"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"github.com/stretchr/testify/require"
)

const (
	// Bucket is the only bucket created by the fixture.
	Bucket = "cms-upload-fixture"
	// Region is the fixture signing region.
	Region = "us-east-1"
	// Origin is the allowed browser preflight origin.
	Origin             = "https://admin.example.test"
	requestTimeout     = 5 * time.Second
	startupTimeout     = 15 * time.Second
	bucketReadyTimeout = 10 * time.Second
	pollInterval       = 100 * time.Millisecond
)

// Fixture contains the isolated storage endpoint and synthetic credentials.
type Fixture struct {
	Endpoint    string
	Credentials aws.Credentials
	Client      *http.Client
}

// Start opens a private RustFS process and creates one bucket for the test.
func Start(ctx context.Context, t *testing.T) Fixture {
	t.Helper()

	return StartForOrigin(ctx, t, Origin)
}

// StartForOrigin allows PUT preflights only from the supplied fixture browser origin.
func StartForOrigin(ctx context.Context, t *testing.T, origin string) Fixture {
	t.Helper()

	var listenerConfig net.ListenConfig

	listener, err := listenerConfig.Listen(ctx, "tcp4", "127.0.0.1:0")
	require.NoError(t, err)

	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	var credentials aws.Credentials

	credentials.AccessKeyID, credentials.SecretAccessKey = rand.Text(), rand.Text()

	directory := t.TempDir()
	process := exec.CommandContext(ctx, "../../../bin/rustfs")
	process.Env = []string{
		"RUSTFS_ADDRESS=" + address,
		"RUSTFS_VOLUMES=" + directory,
		"RUSTFS_ACCESS_KEY=" + credentials.AccessKeyID,
		"RUSTFS_SECRET_KEY=" + credentials.SecretAccessKey,
		"RUSTFS_CONSOLE_ENABLE=false",
		"RUSTFS_CORS_ALLOWED_ORIGINS=" + origin,
		"RUSTFS_OBS_LOG_DIRECTORY=" + directory,
		"RUSTFS_OBS_LOGGER_LEVEL=error",
	}
	require.NoError(t, process.Start())
	t.Cleanup(func() {
		_ = process.Process.Kill()
		_ = process.Wait()
	})

	fixture := Fixture{
		Endpoint: "http://" + address, Credentials: credentials,
		Client: &http.Client{Transport: nil, Jar: nil, Timeout: requestTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
	t.Cleanup(fixture.Client.CloseIdleConnections)

	require.Eventually(t, func() bool {
		request, makeErr := http.NewRequestWithContext(ctx, http.MethodGet, fixture.Endpoint+"/health", http.NoBody)
		if makeErr != nil {
			return false
		}

		response, requestErr := fixture.Client.Do(request)
		if requestErr != nil {
			return false
		}

		_ = response.Body.Close()

		return response.StatusCode == http.StatusOK
	}, startupTimeout, pollInterval)

	fixture.createBucket(ctx, t)

	return fixture
}

// SignedEmptyRequest sends the named request using the fixture credentials.
func (fixture Fixture) SignedEmptyRequest(
	ctx context.Context, t *testing.T, method, path string,
) *http.Response {
	t.Helper()

	return fixture.signedRequest(ctx, t, method, path, nil)
}

// EnableVersioning enables bucket versioning before any test object is written.
func (fixture Fixture) EnableVersioning(ctx context.Context, t *testing.T) {
	t.Helper()

	body := []byte("<VersioningConfiguration><Status>Enabled</Status></VersioningConfiguration>")
	response := fixture.signedRequest(ctx, t, http.MethodPut, "/"+Bucket+"?versioning", body)
	require.NoError(t, response.Body.Close())
	require.Equal(t, http.StatusOK, response.StatusCode)
}

func (fixture Fixture) signedRequest(
	ctx context.Context, t *testing.T, method, path string, body []byte,
) *http.Response {
	t.Helper()

	request, err := http.NewRequestWithContext(ctx, method, fixture.Endpoint+path, bytes.NewReader(body))
	require.NoError(t, err)

	if method == http.MethodHead {
		request.Header.Set("X-Amz-Checksum-Mode", "ENABLED")
	}

	digest := sha256.Sum256(body)
	hash := hex.EncodeToString(digest[:])
	request.Header.Set("X-Amz-Content-Sha256", hash)

	err = v4.NewSigner().SignHTTP(ctx, fixture.Credentials, request, hash, "s3", Region, time.Now())
	require.NoError(t, err)

	response, err := fixture.Client.Do(request)
	// All request destinations and credentials are isolated fixture values.
	if err != nil {
		t.Fatal("fixture S3 request failed")
	}

	return response
}

func (fixture Fixture) createBucket(ctx context.Context, t *testing.T) {
	t.Helper()

	require.Eventually(t, func() bool {
		response := fixture.SignedEmptyRequest(ctx, t, http.MethodPut, "/"+Bucket)
		defer func() { _ = response.Body.Close() }()

		return response.StatusCode == http.StatusOK
	}, bucketReadyTimeout, pollInterval, "RustFS bucket writes did not become ready")
}
