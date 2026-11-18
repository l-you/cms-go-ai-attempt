package media_test

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/media"
)

const stagedImage = "accepted bytes"

func TestStagePayloadReturnsDigestOfExactlyStagedBytes(t *testing.T) {
	t.Parallel()

	want := sha256.Sum256([]byte(stagedImage))

	var staged bytes.Buffer

	digest, err := media.StagePayload(strings.NewReader(stagedImage), &staged, int64(len(stagedImage)), &want)

	require.NoError(t, err)
	assert.Equal(t, stagedImage, staged.String())
	assert.Equal(t, want, digest)
}

func TestStagePayloadRejectsMismatchesWithoutStagingExtraBytes(t *testing.T) {
	t.Parallel()

	wrongChecksum := sha256.Sum256([]byte("not the upload"))

	tests := []struct {
		name     string
		input    string
		length   int64
		checksum *[sha256.Size]byte
		staged   string
		want     error
	}{
		{"short", "short body", 12, nil, "short body", media.ErrPayloadLength},
		{"long", "larger", 5, nil, "large", media.ErrPayloadLength},
		{"zero", stagedImage, 0, nil, "", media.ErrPayloadLength},
		{"over cap", stagedImage, media.MaxUploadBytes + 1, nil, "", media.ErrPayloadLength},
		{"digest", stagedImage, int64(len(stagedImage)), &wrongChecksum, stagedImage, media.ErrPayloadChecksum},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			var staged bytes.Buffer

			digest, err := media.StagePayload(strings.NewReader(test.input), &staged, test.length, test.checksum)

			require.ErrorIs(t, err, test.want)
			assert.Empty(t, digest)
			assert.Equal(t, test.staged, staged.String())
		})
	}
}

func TestStagePayloadAcceptsExactCap(t *testing.T) {
	t.Parallel()

	expected := sha256.Sum256(make([]byte, media.MaxUploadBytes))
	input := io.LimitReader(zeroPayloadReader{}, media.MaxUploadBytes)

	digest, err := media.StagePayload(input, io.Discard, media.MaxUploadBytes, nil)

	require.NoError(t, err)
	assert.Equal(t, expected, digest)
}

func TestStagePayloadDistinguishesInterruptedIO(t *testing.T) {
	t.Parallel()

	expectedLength := int64(len(stagedImage))
	input := io.MultiReader(strings.NewReader(stagedImage), payloadFault{})

	_, err := media.StagePayload(input, io.Discard, expectedLength, nil)
	require.ErrorIs(t, err, media.ErrPayloadTransfer)
	require.NotContains(t, err.Error(), errPayloadFixture.Error())

	_, err = media.StagePayload(payloadFault{}, io.Discard, expectedLength, nil)
	require.ErrorIs(t, err, media.ErrPayloadTransfer)

	_, err = media.StagePayload(payloadBoundaryFault{}, io.Discard, expectedLength, nil)
	require.ErrorIs(t, err, media.ErrPayloadTransfer)

	_, err = media.StagePayload(strings.NewReader(stagedImage), payloadFault{}, expectedLength, nil)
	require.ErrorIs(t, err, media.ErrPayloadTransfer)
}

var errPayloadFixture = errors.New("private fixture detail")

type payloadFault struct{}

func (payloadFault) Read([]byte) (int, error)  { return 0, errPayloadFixture }
func (payloadFault) Write([]byte) (int, error) { return 0, errPayloadFixture }

type zeroPayloadReader struct{}

func (zeroPayloadReader) Read(buffer []byte) (int, error) {
	clear(buffer)

	return len(buffer), nil
}

type payloadBoundaryFault struct{}

func (payloadBoundaryFault) Read(buffer []byte) (int, error) {
	return copy(buffer, stagedImage), errPayloadFixture
}
