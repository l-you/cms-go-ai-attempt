// Package identifier defines UUID values without database or GraphQL dependencies.
package identifier

import (
	"encoding/hex"
	"errors"
	"strings"
)

const (
	binaryLength   = 16
	textLength     = 36
	versionOffset  = 6
	versionShift   = 4
	variantOffset  = 8
	variantMask    = 0xc0
	rfcVariant     = 0x80
	maximumVersion = 8
	cmsVersion     = 7
)

var errUUID = errors.New("invalid UUID")

// ID is an immutable-by-convention, comparable binary UUID; its zero value is invalid.
type ID struct {
	value [binaryLength]byte
}

// Parse accepts the canonical hyphen layout and either hexadecimal case, rejecting nil/invalid variants.
func Parse(value string) (ID, error) {
	if len(value) != textLength {
		return ID{}, errUUID
	}

	const first, second, third, fourth = 8, 13, 18, 23
	if value[first] != '-' || value[second] != '-' || value[third] != '-' || value[fourth] != '-' {
		return ID{}, errUUID
	}

	compact := strings.ReplaceAll(value, "-", "")
	if len(compact) != binaryLength*2 {
		return ID{}, errUUID
	}

	var bytes [binaryLength]byte

	_, err := hex.Decode(bytes[:], []byte(compact))
	if err != nil {
		return ID{}, errUUID
	}

	return FromBytes(bytes)
}

// FromBytes validates copied storage values without retaining adapter-owned memory.
func FromBytes(value [binaryLength]byte) (ID, error) {
	result := ID{value: value}
	if !result.Valid() {
		return ID{}, errUUID
	}

	return result, nil
}

// Valid accepts only RFC UUID variants and versions 1 through 8; nil is rejected.
func (identifier ID) Valid() bool {
	version := identifier.value[versionOffset] >> versionShift

	return identifier.value[variantOffset]&variantMask == rfcVariant && version > 0 && version <= maximumVersion
}

// IsV7 distinguishes application-generated CMS IDs from external identity UUIDs.
func (identifier ID) IsV7() bool {
	return identifier.Valid() && identifier.value[versionOffset]>>versionShift == cmsVersion
}

// Bytes returns a fixed-size value copy suitable for mapping at adapter boundaries.
func (identifier ID) Bytes() [binaryLength]byte {
	return identifier.value
}

// String formats a UUID canonically; it does not imply that a zero value is valid.
func (identifier ID) String() string {
	encoded := hex.EncodeToString(identifier.value[:])

	const first, second, third, fourth = 8, 12, 16, 20

	return encoded[:first] + "-" + encoded[first:second] + "-" + encoded[second:third] + "-" +
		encoded[third:fourth] + "-" + encoded[fourth:]
}
