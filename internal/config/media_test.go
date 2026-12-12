package config_test

import (
	"crypto/rand"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/config"
)

func TestMediaStorageProductionConfiguration(t *testing.T) {
	t.Parallel()

	secret := rand.Text()
	environment := append(configEnvironment(), "CMS_MEDIA_S3_ENDPOINT=https://objects.example.test",
		"CMS_MEDIA_S3_BUCKET=media-test", "CMS_MEDIA_S3_REGION=us-east-1",
		"CMS_MEDIA_S3_ACCESS_KEY_ID="+rand.Text(), "CMS_MEDIA_S3_SECRET_ACCESS_KEY="+secret)

	loaded, err := config.Load(environment)
	require.NoError(t, err)
	require.Equal(t, "https://objects.example.test", loaded.MediaStorage.Endpoint)
	require.NotContains(t, fmt.Sprintf("%+v %#v", loaded, loaded), secret)

	_, err = config.Load(environment[:len(environment)-1])
	require.ErrorContains(t, err, "incomplete media S3 configuration")
}
