package application

import (
	"errors"
	"strings"
)

const (
	maximumCredentialBytes = 4096
	minimumCookieRune      = 0x21
	maximumCookieRune      = 0x7e
)

// CredentialKind is a closed transport-neutral session credential form.
type CredentialKind uint8

const (
	// CredentialCookie identifies one opaque browser-session cookie.
	CredentialCookie CredentialKind = 1
	// CredentialBearer identifies one opaque native-session bearer token.
	CredentialBearer CredentialKind = 2
)

// ErrInvalidCredential never contains the rejected credential.
var ErrInvalidCredential = errors.New("invalid session credential")

// Credential is opaque request-local authentication input, never a principal or diagnostic value.
type Credential struct {
	kind  CredentialKind
	value string
}

// NewCookieCredential accepts RFC cookie-octets without quoting or separators.
func NewCookieCredential(value string) (Credential, error) {
	return newCredential(value, CredentialCookie, validCookieRune)
}

// NewBearerCredential accepts bounded RFC bearer-token characters without guessing provider prefixes.
func NewBearerCredential(value string) (Credential, error) {
	return newCredential(value, CredentialBearer, validBearerRune)
}

func newCredential(value string, kind CredentialKind, validRune func(rune) bool) (Credential, error) {
	if len(value) == 0 || len(value) > maximumCredentialBytes {
		return Credential{}, ErrInvalidCredential
	}

	for _, character := range value {
		if !validRune(character) {
			return Credential{}, ErrInvalidCredential
		}
	}

	return Credential{kind: kind, value: value}, nil
}

func validCookieRune(character rune) bool {
	return character >= minimumCookieRune && character <= maximumCookieRune &&
		!strings.ContainsRune("\",;\\", character)
}

func validBearerRune(character rune) bool {
	return (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') ||
		(character >= '0' && character <= '9') || strings.ContainsRune("-._~+/=", character)
}

// Valid distinguishes constructed credentials from the invalid zero value.
func (credential Credential) Valid() bool {
	return credential.value != "" && (credential.kind == CredentialCookie || credential.kind == CredentialBearer)
}

// Kind identifies how the provider adapter must send the credential.
func (credential Credential) Kind() CredentialKind { return credential.kind }

// Value is for the provider adapter only; never log, persist or return it through an API.
func (credential Credential) Value() string { return credential.value }

// String redacts ordinary formatting.
func (credential Credential) String() string { return "[redacted]" }

// GoString redacts Go-syntax formatting as well.
func (credential Credential) GoString() string { return "[redacted]" }
