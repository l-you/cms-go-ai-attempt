package admin_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestDirectoryDeactivationSharesOneOperationDeadline(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	directory := directoryFixture(t, func(writer http.ResponseWriter, request *http.Request) {
		calls.Add(1)

		timer := time.NewTimer(200 * time.Millisecond)
		defer timer.Stop()

		select {
		case <-timer.C:
		case <-request.Context().Done():
			return
		}

		reply := validReply
		if request.Method == http.MethodPatch {
			reply = strings.ReplaceAll(reply, "active", "inactive")
		}

		writer.Header().Set("Content-Type", "application/json")
		_, err := io.WriteString(writer, reply)
		assert.NoError(t, err)
	}, 300*time.Millisecond)
	target, err := identifier.Parse(identityUUID)
	require.NoError(t, err)
	changed, err := directory.Deactivate(t.Context(), target)
	require.ErrorIs(t, err, context.DeadlineExceeded)
	assert.False(t, changed)
	assert.EqualValues(t, 2, calls.Load())
}
