package identifier

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"time"
)

// NewV7 generates an RFC 9562 UUID with the supplied Unix millisecond and 74 random bits.
// It is stateless: IDs within a millisecond or after clock rollback are not monotonic.
// Callers supply their clock; persistent ordering must use explicit timestamps and ID ties.
func NewV7(instant time.Time) (ID, error) {
	const (
		maximumMilliseconds = 1<<48 - 1
		versionRandomMask   = 0x0f
	)

	// Check the full instant before UnixMilli: extreme time.Time values can overflow it.
	if instant.Before(time.UnixMilli(0)) || !instant.Before(time.UnixMilli(maximumMilliseconds+1)) {
		return ID{}, errUUID
	}

	milliseconds := instant.UnixMilli()
	if milliseconds < 0 || milliseconds > maximumMilliseconds {
		return ID{}, errUUID
	}

	var value [binaryLength]byte

	_, err := rand.Read(value[:])
	if err != nil {
		return ID{}, fmt.Errorf("generate UUID entropy: %w", err)
	}

	var timestamp [8]byte

	binary.BigEndian.PutUint64(timestamp[:], uint64(milliseconds))
	copy(value[:versionOffset], timestamp[2:])
	value[versionOffset] = value[versionOffset]&versionRandomMask | cmsVersion<<versionShift
	value[variantOffset] = value[variantOffset]&^variantMask | rfcVariant

	return ID{value: value}, nil
}
