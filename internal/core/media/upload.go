// Package media defines image upload values independently of storage providers.
package media

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const (
	// MaxUploadBytes is the limit for single-part image uploads.
	MaxUploadBytes = 20 << 20
	// UploadLifetime is the maximum age of an issued upload intent.
	UploadLifetime = 15 * time.Minute
	// MaxFilenameBytes bounds the UTF-8 display basename.
	MaxFilenameBytes = 255
	// MaxUploadMIMEBytes bounds the canonical MIME label.
	MaxUploadMIMEBytes = 127
)

var (
	// ErrUploadFilename identifies invalid display basenames.
	ErrUploadFilename = errors.New("invalid upload filename")
	// ErrUploadMIME identifies unsupported declared MIME labels.
	ErrUploadMIME = errors.New("invalid declared image MIME type")
	// ErrUploadSize identifies an unsupported byte length.
	ErrUploadSize = errors.New("invalid upload byte length")
	// ErrUploadChecksum identifies a checksum whose shape is not SHA-256.
	ErrUploadChecksum = errors.New("invalid upload SHA-256 checksum")
	// ErrUploadID identifies a non-CMS upload ID.
	ErrUploadID       = errors.New("invalid upload ID")
	declaredImageMIME = regexp.MustCompile(`^image/[a-z0-9][a-z0-9.+-]*$`)
)

// UploadMetadata binds the declared object to a request without retaining client memory.
// The declared MIME label is an assertion for the worker to verify.
type UploadMetadata struct {
	filename      string
	mime          string
	byteLength    int64
	checksum      [sha256.Size]byte
	hasChecksum   bool
	initialLocale locale.Code
	initialText   LocalizedText
}

// NewUploadMetadata validates the bounded declaration and preserves the exact display basename.
// A nil checksum is absent. When supplied, its contents are copied.
func NewUploadMetadata(filename, mime string, byteLength int64, checksum []byte) (UploadMetadata, error) {
	switch {
	case !validUploadFilename(filename):
		return UploadMetadata{}, ErrUploadFilename
	case len(mime) > MaxUploadMIMEBytes || !declaredImageMIME.MatchString(mime) ||
		mime == "image/svg+xml" || mime == "image/svg":
		return UploadMetadata{}, ErrUploadMIME
	case byteLength < 1 || byteLength > MaxUploadBytes:
		return UploadMetadata{}, ErrUploadSize
	case checksum != nil && len(checksum) != sha256.Size:
		return UploadMetadata{}, ErrUploadChecksum
	}

	var initial LocalizedText

	result := UploadMetadata{
		filename: filename, mime: mime, byteLength: byteLength,
		checksum: [sha256.Size]byte{}, hasChecksum: checksum != nil,
		initialLocale: "", initialText: initial,
	}
	copy(result.checksum[:], checksum)

	return result, nil
}

// Valid reports whether the declaration came from NewUploadMetadata.
func (metadata UploadMetadata) Valid() bool { return metadata.byteLength > 0 }

// Filename returns the exact basename for display.
func (metadata UploadMetadata) Filename() string { return metadata.filename }

// MIME returns the bounded canonical HTTP Content-Type declaration.
func (metadata UploadMetadata) MIME() string { return metadata.mime }

// ByteLength returns the declared object length in bytes.
func (metadata UploadMetadata) ByteLength() int64 { return metadata.byteLength }

// SHA256 returns a fixed-size copy and whether the client declared a digest.
func (metadata UploadMetadata) SHA256() ([sha256.Size]byte, bool) {
	return metadata.checksum, metadata.hasChecksum
}

// Fingerprint binds a scoped upload idempotency key to its exact declaration.
func (metadata UploadMetadata) Fingerprint() [sha256.Size]byte {
	encoded := binary.AppendVarint([]byte("cms.media.upload/v1\x00"), int64(len(metadata.filename)))
	encoded = append(encoded, metadata.filename...)
	encoded = binary.AppendVarint(encoded, int64(len(metadata.mime)))
	encoded = append(encoded, metadata.mime...)
	encoded = binary.AppendVarint(encoded, metadata.byteLength)

	if metadata.hasChecksum {
		encoded = append(encoded, metadata.checksum[:]...)
	}

	base := sha256.Sum256(encoded)
	if metadata.initialLocale != "" {
		return metadata.localizedFingerprint(base)
	}

	return base
}

// TemporaryUploadKey derives storage identity only from a new CMS upload UUID.
func TemporaryUploadKey(id identifier.ID) (string, error) {
	if !id.IsV7() {
		return "", ErrUploadID
	}

	return "uploads/" + id.String(), nil
}

func validUploadFilename(filename string) bool {
	if len(filename) > MaxFilenameBytes || !utf8.ValidString(filename) || strings.ContainsAny(filename, `/\`) {
		return false
	}

	switch strings.TrimSpace(filename) {
	case "", ".", "..":
		return false
	}

	return strings.IndexFunc(filename, unicode.IsControl) == -1
}
