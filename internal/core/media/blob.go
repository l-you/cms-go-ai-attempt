package media

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// BlobIdentity identifies one bounded byte sequence independently of its metadata.
type BlobIdentity struct {
	digest [sha256.Size]byte
	length int64
}

// NewBlobIdentity binds the hash and length returned by staging.
func NewBlobIdentity(digest [sha256.Size]byte, length int64) (BlobIdentity, error) {
	if length < 1 || length > MaxUploadBytes {
		return BlobIdentity{}, ErrPayloadLength
	}

	return BlobIdentity{digest: digest, length: length}, nil
}

// ByteLength returns the exact length of the verified payload.
func (blob BlobIdentity) ByteLength() int64 { return blob.length }

// SHA256 returns the digest of the verified payload.
func (blob BlobIdentity) SHA256() [sha256.Size]byte { return blob.digest }

// Key matches the PostgreSQL generated blob object key.
func (blob BlobIdentity) Key() string {
	if blob.length == 0 {
		return ""
	}

	return "blobs/sha256/" + hex.EncodeToString(blob.digest[:]) + "/" + strconv.FormatInt(blob.length, 10)
}
