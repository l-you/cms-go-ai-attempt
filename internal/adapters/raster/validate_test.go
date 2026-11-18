package raster_test

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/raster"
)

const (
	mimePNG          = "image/png"
	mimeJPEG         = "image/jpeg"
	mimeWebP         = "image/webp"
	onePixelWebP     = "UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA"
	pngIHDRDataStart = 16
	pngIHDRDataEnd   = 29
	pngIHDRCRCEnd    = 33
)

func TestValidateDecodesStagedPNGJPEGAndWebP(t *testing.T) {
	t.Parallel()

	picture := image.NewRGBA(image.Rect(0, 0, 2, 3))

	var pngImage, jpegImage bytes.Buffer

	require.NoError(t, png.Encode(&pngImage, picture))
	require.NoError(t, jpeg.Encode(&jpegImage, picture, nil))

	webpImage, err := base64.StdEncoding.DecodeString(onePixelWebP)
	require.NoError(t, err)

	tests := []struct {
		mime string
		body []byte
		want image.Point
	}{
		{mimePNG, pngImage.Bytes(), image.Pt(2, 3)},
		{mimeJPEG, jpegImage.Bytes(), image.Pt(2, 3)},
		{mimeWebP, webpImage, image.Pt(1, 1)},
	}

	for _, test := range tests {
		t.Run(test.mime, func(t *testing.T) {
			t.Parallel()

			staged := bytes.NewReader(test.body)

			_, err := staged.Seek(0, io.SeekEnd)
			require.NoError(t, err)

			size, err := raster.Validate(staged, test.mime)
			require.NoError(t, err)
			assert.Equal(t, test.want, size)
		})
	}
}

func TestValidateRejectsWrongMIMEAndTruncatedBody(t *testing.T) {
	t.Parallel()

	body := samplePNG(t)

	_, err := raster.Validate(bytes.NewReader(body), mimeJPEG)
	require.ErrorIs(t, err, raster.ErrRasterInvalid)

	_, err = raster.Validate(bytes.NewReader(body[:len(body)-12]), mimePNG)
	require.ErrorIs(t, err, raster.ErrRasterInvalid)

	_, err = raster.Validate(bytes.NewReader(body), "image/svg+xml")
	require.ErrorIs(t, err, raster.ErrRasterUnsupported)
}

func TestValidateRejectsDimensionsFromHeaderBeforeDecoding(t *testing.T) {
	t.Parallel()

	for _, bounds := range [][2]uint32{{8193, 1}, {4097, 4096}} {
		body := samplePNG(t)
		binary.BigEndian.PutUint32(body[pngIHDRDataStart:], bounds[0])
		binary.BigEndian.PutUint32(body[pngIHDRDataStart+4:], bounds[1])
		binary.BigEndian.PutUint32(body[pngIHDRDataEnd:pngIHDRCRCEnd], crc32.ChecksumIEEE(body[12:pngIHDRDataEnd]))

		_, err := raster.Validate(bytes.NewReader(body), mimePNG)
		require.ErrorIs(t, err, raster.ErrRasterDimensions)
	}
}

func samplePNG(t *testing.T) []byte {
	t.Helper()

	var encoded bytes.Buffer

	require.NoError(t, png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 3))))

	return encoded.Bytes()
}

func TestValidateBoundsHeaderScan(t *testing.T) {
	t.Parallel()

	var encoded bytes.Buffer

	require.NoError(t, jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 3)), nil))

	const (
		markerLength       = 0xffff
		markerLengthBytes  = 2
		oversizeAPPMarkers = 17
		jpegStartLength    = 2
	)

	app := make([]byte, markerLength+markerLengthBytes)
	app[0], app[1] = 0xff, 0xe3
	binary.BigEndian.PutUint16(app[markerLengthBytes:], markerLength)

	original := encoded.Bytes()
	stuffed := make([]byte, 0, len(original)+oversizeAPPMarkers*len(app))
	stuffed = append(stuffed, original[:jpegStartLength]...)

	for range oversizeAPPMarkers {
		stuffed = append(stuffed, app...)
	}

	stuffed = append(stuffed, original[jpegStartLength:]...)

	config, err := jpeg.DecodeConfig(bytes.NewReader(stuffed))
	require.NoError(t, err)
	require.Equal(t, 2, config.Width)

	_, err = raster.Validate(bytes.NewReader(stuffed), mimeJPEG)
	require.ErrorIs(t, err, raster.ErrRasterInvalid)
}
