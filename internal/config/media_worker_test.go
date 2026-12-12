package config_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

func TestLoadMediaWorkerRequiresOnlyPrivateMediaSettings(t *testing.T) {
	t.Parallel()

	environment := []string{
		"CMS_ENV=test", workerEnvironment()[1],
		"CMS_WORKER_S3_ENDPOINT=http://127.0.0.1:9000",
		"CMS_WORKER_S3_UPLOAD_BUCKET=uploads", "CMS_WORKER_S3_BLOB_BUCKET=blobs",
		"CMS_WORKER_S3_REGION=us-east-1",
		"CMS_WORKER_S3_ACCESS_KEY_ID=private-fixture-id", "CMS_WORKER_S3_SECRET_ACCESS_KEY=private-fixture-key",
	}
	worker, err := config.LoadMediaWorker(environment)
	require.NoError(t, err)
	require.Equal(t, "uploads", worker.MediaStorage.Bucket)
	require.Equal(t, "blobs", worker.MediaBlobBucket)
	require.NotContains(t, fmt.Sprintf("%#v", worker), "private-fixture")

	_, err = config.LoadMediaWorker(environment[:len(environment)-1])
	require.Error(t, err)

	_, err = config.LoadMediaWorker(append(environment, workerEnvironment()[2]))
	require.Error(t, err)
}
