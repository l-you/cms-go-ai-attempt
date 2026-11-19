package raster_test

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/raster"
)

const mimeGIF = "image/gif"

func TestValidateGIFPreservesLogicalCanvasAndEveryFrame(t *testing.T) {
	t.Parallel()

	canvas := image.Pt(3, 2)
	for _, count := range []int{1, 2} {
		body := encodedGIF(t, canvas, image.Rect(1, 0, 3, 2), count)
		size, err := raster.Validate(bytes.NewReader(body), mimeGIF)
		require.NoError(t, err)
		require.Equal(t, canvas, size)

		decoded, err := gif.DecodeAll(bytes.NewReader(body))
		require.NoError(t, err)
		require.Len(t, decoded.Image, count)
	}
}

func TestValidateGIFAcceptsTheApprovedBoundary(t *testing.T) {
	t.Parallel()

	for _, body := range [][]byte{
		encodedGIF(t, image.Pt(512, 512), image.Rect(0, 0, 1, 1), 64),
		encodedGIF(t, image.Pt(1, 1), image.Rect(0, 0, 1, 1), 1024),
	} {
		_, err := raster.Validate(bytes.NewReader(body), mimeGIF)
		require.NoError(t, err)
	}
}

func TestValidateGIFRejectsInvalidLaterFrameAndMissingTrailer(t *testing.T) {
	t.Parallel()

	body := encodedGIF(t, image.Pt(3, 2), image.Rect(0, 0, 3, 2), 2)
	last := bytes.LastIndexByte(body, 0x2c)
	require.Greater(t, last, 13)

	damaged := bytes.Clone(body)
	require.EqualValues(t, 2, damaged[last+10])

	damaged[last+10] = 1

	for _, invalid := range [][]byte{damaged, body[:last], body[:len(body)-1]} {
		_, err := raster.Validate(bytes.NewReader(invalid), mimeGIF)
		require.ErrorIs(t, err, raster.ErrRasterInvalid)
	}
}

func TestValidateGIFPreflightsFrameAndCanvasBudgets(t *testing.T) {
	t.Parallel()

	for _, body := range [][]byte{
		encodedGIF(t, image.Pt(4096, 4096), image.Rect(0, 0, 1, 1), 2),
		encodedGIF(t, image.Pt(1, 1), image.Rect(0, 0, 1, 1), 1025),
	} {
		first := bytes.IndexByte(body, 0x2c)
		require.Greater(t, first, 13)

		body[first+10] = 1
		_, err := raster.Validate(bytes.NewReader(body), mimeGIF)
		require.ErrorIs(t, err, raster.ErrRasterDimensions)
	}
}

func TestValidateGIFRejectsOutOfCanvasDescriptor(t *testing.T) {
	t.Parallel()

	body := encodedGIF(t, image.Pt(3, 2), image.Rect(0, 0, 3, 2), 1)
	frame := bytes.IndexByte(body, 0x2c)
	require.Greater(t, frame, 13)
	binary.LittleEndian.PutUint16(body[frame+5:frame+7], 4)
	_, err := raster.Validate(bytes.NewReader(body), mimeGIF)
	require.ErrorIs(t, err, raster.ErrRasterDimensions)
}

func encodedGIF(t *testing.T, canvas image.Point, bounds image.Rectangle, count int) []byte {
	t.Helper()

	palette := color.Palette{color.Black, color.White}

	sequence := gif.GIF{
		Image: make([]*image.Paletted, count), Delay: make([]int, count), Disposal: nil, LoopCount: 0,
		Config: image.Config{ColorModel: palette, Width: canvas.X, Height: canvas.Y}, BackgroundIndex: 0,
	}

	for index := range count {
		sequence.Image[index] = image.NewPaletted(bounds, palette)
		sequence.Delay[index] = 2
	}

	var encoded bytes.Buffer

	require.NoError(t, gif.EncodeAll(&encoded, &sequence))

	return encoded.Bytes()
}
