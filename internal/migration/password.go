// Package migration converts strictly bounded legacy data for the private CMS importer.
package migration

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
)

const (
	payloadSaltBytes = 32
	payloadHashBytes = 512
	payloadPHCPrefix = "$pbkdf2-sha256$i=25000,l=512$"
)

// ErrInvalidPayloadPassword identifies an unsupported or incomplete legacy credential.
var ErrInvalidPayloadPassword = errors.New("invalid Payload password credential")

// PayloadPassword is a validated imported credential with redacted diagnostic formatting.
type PayloadPassword struct {
	phc string
}

// ConvertPayloadPassword preserves the exact ASCII hex salt consumed by Payload's PBKDF2.
func ConvertPayloadPassword(salt, hash string) (PayloadPassword, error) {
	if len(salt) != hex.EncodedLen(payloadSaltBytes) || len(hash) != hex.EncodedLen(payloadHashBytes) {
		return PayloadPassword{}, ErrInvalidPayloadPassword
	}

	var decodedSalt [payloadSaltBytes]byte

	_, err := hex.Decode(decodedSalt[:], []byte(salt))
	if err != nil {
		return PayloadPassword{}, ErrInvalidPayloadPassword
	}

	var decodedHash [payloadHashBytes]byte

	_, err = hex.Decode(decodedHash[:], []byte(hash))
	if err != nil {
		return PayloadPassword{}, ErrInvalidPayloadPassword
	}

	encoding := base64.RawStdEncoding
	phc := payloadPHCPrefix + encoding.EncodeToString([]byte(salt)) + "$" + encoding.EncodeToString(decodedHash[:])

	return PayloadPassword{phc: phc}, nil
}

// PHC exposes the credential only for constructing the private Ory Admin import request.
func (credential PayloadPassword) PHC() (string, error) {
	if credential.phc == "" {
		return "", ErrInvalidPayloadPassword
	}

	return credential.phc, nil
}

// String redacts the imported credential in text diagnostics.
func (PayloadPassword) String() string { return "[redacted Payload password]" }

// GoString also redacts Go-syntax diagnostics.
func (credential PayloadPassword) GoString() string { return credential.String() }
