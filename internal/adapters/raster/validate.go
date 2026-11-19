// Package raster validates staged image bytes with the worker's raster decoders.
package raster

import (
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"

	"golang.org/x/image/webp"
)

const (
	maxRasterHeader = 1 << 20
	maxRasterSide   = 8192
	maxRasterPixels = 16 << 20
)

var (
	// ErrRasterUnsupported identifies a MIME type without a configured decoder.
	ErrRasterUnsupported = errors.New("unsupported raster MIME")
	// ErrRasterInvalid identifies invalid image bytes for the selected decoder.
	ErrRasterInvalid = errors.New("invalid raster image")
	// ErrRasterDimensions identifies a decoded size outside the worker limit.
	ErrRasterDimensions = errors.New("raster dimensions exceed validation limits")
	// ErrRasterStaging identifies an inaccessible staged image.
	ErrRasterStaging = errors.New("staged raster is unavailable")
)

type decoder struct {
	config func(io.Reader) (image.Config, error)
	decode func(io.Reader) (image.Image, error)
}

// Validate rewinds staged bytes, checks the header budget, then decodes the
// image and confirms its dimensions. The caller owns the staged byte limit.
func Validate(staged io.ReadSeeker, mime string) (image.Point, error) {
	codec, err := decoderFor(mime)
	if err != nil {
		return image.Point{}, err
	}

	size, err := readRasterConfig(staged, codec)
	if err != nil {
		return image.Point{}, err
	}

	_, err = staged.Seek(0, io.SeekStart)
	if err != nil {
		return image.Point{}, ErrRasterStaging
	}

	if mime == "image/gif" {
		return validateGIF(staged, size)
	}

	picture, err := codec.decode(staged)
	if err != nil || picture.Bounds().Size() != size {
		return image.Point{}, ErrRasterInvalid
	}

	return size, nil
}

func readRasterConfig(staged io.ReadSeeker, codec decoder) (image.Point, error) {
	_, err := staged.Seek(0, io.SeekStart)
	if err != nil {
		return image.Point{}, ErrRasterStaging
	}

	header := io.LimitReader(staged, maxRasterHeader)

	config, err := codec.config(header)
	if err != nil {
		return image.Point{}, ErrRasterInvalid
	}

	if config.Width < 1 || config.Height < 1 ||
		config.Width > maxRasterSide || config.Height > maxRasterSide ||
		config.Width > maxRasterPixels/config.Height {
		return image.Point{}, ErrRasterDimensions
	}

	return image.Pt(config.Width, config.Height), nil
}

func decoderFor(mime string) (decoder, error) {
	switch mime {
	case "image/gif":
		return decoder{config: gif.DecodeConfig, decode: gif.Decode}, nil
	case "image/jpeg":
		return decoder{config: jpeg.DecodeConfig, decode: jpeg.Decode}, nil
	case "image/png":
		return decoder{config: png.DecodeConfig, decode: png.Decode}, nil
	case "image/webp":
		return decoder{config: webp.DecodeConfig, decode: webp.Decode}, nil
	default:
		return decoder{}, ErrRasterUnsupported
	}
}
