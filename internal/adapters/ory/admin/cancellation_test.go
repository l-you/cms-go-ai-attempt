package admin_test

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestDirectoryCancellationReleasesBodyAndBusyAdmission(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	ended := make(chan struct{})

	var calls atomic.Int32

	directory := directoryFixture(t, func(writer http.ResponseWriter, request *http.Request) {
		if calls.Add(1) != 1 {
			writer.WriteHeader(http.StatusInternalServerError)

			return
		}

		writer.Header().Set("Content-Type", "application/json")
		_, err := io.WriteString(writer, `{"id":`)
		assert.NoError(t, err)

		controller := http.NewResponseController(writer)
		assert.NoError(t, controller.Flush())
		close(started)
		<-request.Context().Done()
		close(ended)
	}, 5*time.Second)
	commandID, email := directoryInputs(t)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	first := make(chan error, 1)

	go func() {
		_, _, err := directory.Find(ctx, commandID, email)
		first <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("private provider did not begin the actual response")
	}

	busy := make(chan error, 1)

	go func() {
		_, _, err := directory.Find(t.Context(), commandID, email)
		busy <- err
	}()

	select {
	case err := <-busy:
		require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
	case <-time.After(500 * time.Millisecond):
		t.Fatal("busy directory must reject without queuing behind the provider")
	}

	cancel()

	select {
	case err := <-first:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("caller cancellation did not stop the private provider body")
	}

	select {
	case <-ended:
	case <-time.After(time.Second):
		t.Fatal("caller cancellation did not close the upstream request")
	}

	assert.EqualValues(t, 1, calls.Load())
}
