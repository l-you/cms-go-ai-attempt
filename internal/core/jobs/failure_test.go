package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestJobFailureClassIsClosed(t *testing.T) {
	t.Parallel()

	assert.EqualValues(t, 1, jobs.LeaseExpired)

	class, err := jobs.ParseFailureClass(1)
	require.NoError(t, err)
	assert.Equal(t, jobs.LeaseExpired, class)
	assert.True(t, class.Valid())

	for _, value := range []int16{-32768, -1, 0, 2, 32767} {
		assert.False(t, jobs.FailureClass(value).Valid())
		class, err = jobs.ParseFailureClass(value)
		require.Error(t, err)
		assert.Zero(t, class)
	}
}
