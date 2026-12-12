package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobKindsHaveStableNumbers(t *testing.T) {
	t.Parallel()

	kinds := []jobs.Kind{
		jobs.Translate, jobs.GenerateImage, jobs.GenerateSEOText, jobs.SearchRebuild, jobs.SocialPublish,
		jobs.CleanUploads, jobs.DeleteBlob, jobs.CleanAICalls, jobs.ProvisionIdentity, jobs.DeactivateIdentity,
		jobs.VerifyMediaUpload, jobs.PrunePostAutosaves,
	}

	for index, kind := range kinds {
		assert.Equal(t, int16(index+1), int16(kind))
		assert.True(t, kind.Valid())

		parsed, err := jobs.ParseKind(int16(index + 1))
		require.NoError(t, err)
		assert.Equal(t, kind, parsed)
	}

	for _, value := range []int16{-32768, -1, 0, 13, 32767} {
		assert.False(t, jobs.Kind(value).Valid())
		parsed, err := jobs.ParseKind(value)
		require.Error(t, err)
		assert.Zero(t, parsed)
	}
}
