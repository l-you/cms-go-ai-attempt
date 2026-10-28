package identity

import (
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"
)

const maximumEmailBytes = 254

var errEmail = errors.New("invalid CMS email")

// Email holds a normalized plain mailbox, without display names or header syntax.
type Email struct {
	value string
}

// ParseEmail lowercases the entire identifier consistently with Ory's password identifiers.
func ParseEmail(value string) (Email, error) {
	if !utf8.ValidString(value) {
		return Email{}, errEmail
	}

	normalized := strings.ToLower(strings.TrimSpace(value))
	if len(normalized) == 0 || len(normalized) > maximumEmailBytes {
		return Email{}, errEmail
	}

	address, err := mail.ParseAddress(normalized)
	if err != nil || address.Name != "" || address.Address != normalized {
		return Email{}, errEmail
	}

	return Email{value: normalized}, nil
}

// Valid distinguishes a parsed mailbox from the invalid zero value.
func (email Email) Valid() bool {
	return email.value != ""
}

// String returns the normalized mailbox; callers must never include it in diagnostics.
func (email Email) String() string {
	return email.value
}
