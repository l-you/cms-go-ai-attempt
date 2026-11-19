package raster_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/gif"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/raster"
)

func FuzzGIFValidation(f *testing.F) {
	const sample = "R0lGODlhAwACAIAAAAAAAP///yH/C05FVFNDQVBFMi4wAwEAAAAh+QQAAgAAACwAAAAA" +
		"AwACAAACAoRfACH5BAACAAAALAAAAAADAAIAAAICjF8AOw=="

	seed, err := base64.StdEncoding.DecodeString(sample)
	if err != nil {
		f.Fatal(err)
	}

	f.Add(seed)
	f.Add(seed[:len(seed)-1])
	f.Fuzz(func(t *testing.T, data []byte) {
		size, err := raster.Validate(bytes.NewReader(data), mimeGIF)
		if err != nil {
			return
		}

		decoded, err := gif.DecodeAll(bytes.NewReader(data))
		require.NoError(t, err)
		require.NotEmpty(t, decoded.Image)
		require.Equal(t, image.Pt(decoded.Config.Width, decoded.Config.Height), size)
		require.LessOrEqual(t, len(decoded.Image), 1024)
		require.Positive(t, size.X)
		require.LessOrEqual(t, size.X, 8192)
		require.Positive(t, size.Y)
		require.LessOrEqual(t, size.Y, 8192)
		pixels := int64(size.X) * int64(size.Y) * int64(len(decoded.Image))
		require.LessOrEqual(t, pixels, int64(16<<20))
	})
}
