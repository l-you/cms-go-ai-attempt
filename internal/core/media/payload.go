package media

import (
	"crypto/sha256"
	"errors"
	"io"
)

var (
	// ErrPayloadLength identifies a payload outside its accepted byte length.
	ErrPayloadLength = errors.New("media payload length mismatch")
	// ErrPayloadChecksum identifies a payload that differs from its accepted digest.
	ErrPayloadChecksum = errors.New("media payload checksum mismatch")
	// ErrPayloadTransfer redacts errors from reading or staging the payload.
	ErrPayloadTransfer = errors.New("media payload transfer failed")
)

// StagePayload streams one bounded payload to staging and hashes the staged bytes.
// A failed call may leave partial bytes in staging, which the caller must discard.
func StagePayload(
	source io.Reader, staging io.Writer, length int64, expected *[sha256.Size]byte,
) ([sha256.Size]byte, error) {
	if length < 1 || length > MaxUploadBytes {
		return [sha256.Size]byte{}, ErrPayloadLength
	}

	hasher := sha256.New()

	copied, err := io.Copy(io.MultiWriter(staging, hasher), io.LimitReader(source, length))
	if err != nil {
		return [sha256.Size]byte{}, ErrPayloadTransfer
	}

	if copied != length {
		return [sha256.Size]byte{}, ErrPayloadLength
	}

	var extra [1]byte

	count, err := io.ReadFull(source, extra[:])
	if count != 0 {
		return [sha256.Size]byte{}, ErrPayloadLength
	}

	if !errors.Is(err, io.EOF) {
		return [sha256.Size]byte{}, ErrPayloadTransfer
	}

	var digest [sha256.Size]byte

	hasher.Sum(digest[:0])

	if expected != nil && digest != *expected {
		return [sha256.Size]byte{}, ErrPayloadChecksum
	}

	return digest, nil
}
