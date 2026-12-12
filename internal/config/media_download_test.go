package config_test

import (
	"crypto/rand"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

func TestMediaDownloadStorageIsSeparateAndRedacted(t *testing.T) {
	t.Parallel()

	secret := rand.Text()
	environment := append(configEnvironment(),
		"CMS_MEDIA_DOWNLOAD_S3_ENDPOINT=https://download.example.test",
		"CMS_MEDIA_DOWNLOAD_S3_BUCKET=media-final", "CMS_MEDIA_DOWNLOAD_S3_REGION=us-east-1",
		"CMS_MEDIA_DOWNLOAD_S3_ACCESS_KEY_ID="+rand.Text(), "CMS_MEDIA_DOWNLOAD_S3_SECRET_ACCESS_KEY="+secret)
	loaded, err := config.Load(environment)
	require.NoError(t, err)
	require.Equal(t, "https://download.example.test", loaded.MediaDownloadStorage.Endpoint)
	require.Equal(t, "media-final", loaded.MediaDownloadStorage.Bucket)
	require.Empty(t, loaded.MediaStorage.Endpoint)
	require.NotContains(t, fmt.Sprintf("%+v %#v", loaded, loaded), secret)

	_, err = config.Load(environment[:len(environment)-1])
	require.ErrorContains(t, err, "incomplete media download S3 configuration")

	environment[len(environment)-5] = "CMS_MEDIA_DOWNLOAD_S3_ENDPOINT=http://download.example.test"
	_, err = config.Load(environment)
	require.ErrorContains(t, err, "CMS_MEDIA_DOWNLOAD_S3_ENDPOINT")
}
