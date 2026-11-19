package raster

import (
	"bufio"
	"encoding/binary"
	"image"
	"image/gif"
	"io"
)

const (
	maxGIFFrames            = 1024
	gifColorComponents      = 3
	gifHeaderBytes          = 13
	gifImageBlock      byte = 0x2c
	gifExtensionBlock  byte = 0x21
	gifTrailer         byte = 0x3b
	gifColorTableFlag  byte = 0x80
	gifColorTableMask  byte = 7
)

func validateGIF(staged io.ReadSeeker, canvas image.Point) (image.Point, error) {
	frames, err := scanGIFFrames(staged, canvas)
	if err != nil {
		return image.Point{}, err
	}

	_, err = staged.Seek(0, io.SeekStart)
	if err != nil {
		return image.Point{}, ErrRasterStaging
	}

	sequence, err := gif.DecodeAll(staged)
	if err != nil || len(sequence.Image) != frames ||
		sequence.Config.Width != canvas.X || sequence.Config.Height != canvas.Y {
		return image.Point{}, ErrRasterInvalid
	}

	return canvas, nil
}

func scanGIFFrames(staged io.Reader, canvas image.Point) (int, error) {
	reader := bufio.NewReader(staged)

	var header [gifHeaderBytes]byte

	_, err := io.ReadFull(reader, header[:])
	if err != nil {
		return 0, ErrRasterInvalid
	}

	err = skipGIFColorTable(reader, header[10])
	if err != nil {
		return 0, err
	}

	frames := 0
	maximum := min(maxGIFFrames, maxRasterPixels/(canvas.X*canvas.Y))

	for {
		block, err := reader.ReadByte()
		if err != nil {
			return 0, ErrRasterInvalid
		}

		if block == gifTrailer {
			if frames == 0 {
				return 0, ErrRasterInvalid
			}

			return frames, nil
		}

		if block == gifImageBlock {
			frames++
			if frames > maximum {
				return 0, ErrRasterDimensions
			}
		}

		err = skipGIFBlock(reader, block, canvas)
		if err != nil {
			return 0, err
		}
	}
}

func skipGIFBlock(reader *bufio.Reader, block byte, canvas image.Point) error {
	switch block {
	case gifExtensionBlock:
		_, err := reader.ReadByte()
		if err != nil {
			return ErrRasterInvalid
		}

		return skipGIFSubBlocks(reader)
	case gifImageBlock:
		return skipGIFImage(reader, canvas)
	default:
		return ErrRasterInvalid
	}
}

func skipGIFImage(reader *bufio.Reader, canvas image.Point) error {
	var descriptor [9]byte

	_, err := io.ReadFull(reader, descriptor[:])
	if err != nil {
		return ErrRasterInvalid
	}

	if !gifFrameWithinCanvas(descriptor, canvas) {
		return ErrRasterDimensions
	}

	err = skipGIFColorTable(reader, descriptor[8])
	if err != nil {
		return err
	}

	_, err = reader.ReadByte()
	if err != nil {
		return ErrRasterInvalid
	}

	return skipGIFSubBlocks(reader)
}

func gifFrameWithinCanvas(descriptor [9]byte, canvas image.Point) bool {
	left := int(binary.LittleEndian.Uint16(descriptor[0:2]))
	top := int(binary.LittleEndian.Uint16(descriptor[2:4]))
	width := int(binary.LittleEndian.Uint16(descriptor[4:6]))
	height := int(binary.LittleEndian.Uint16(descriptor[6:8]))

	return width > 0 && height > 0 && left <= canvas.X-width && top <= canvas.Y-height
}

func skipGIFColorTable(reader *bufio.Reader, packed byte) error {
	if packed&gifColorTableFlag == 0 {
		return nil
	}

	size := gifColorComponents << (1 + (packed & gifColorTableMask))

	_, err := reader.Discard(size)
	if err != nil {
		return ErrRasterInvalid
	}

	return nil
}

func skipGIFSubBlocks(reader *bufio.Reader) error {
	for {
		length, err := reader.ReadByte()
		if err != nil {
			return ErrRasterInvalid
		}

		if length == 0 {
			return nil
		}

		_, err = reader.Discard(int(length))
		if err != nil {
			return ErrRasterInvalid
		}
	}
}
