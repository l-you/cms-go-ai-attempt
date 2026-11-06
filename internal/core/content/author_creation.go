package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errAuthorCreation = errors.New("invalid author creation command")

// AuthorCreation is a normalized shared profile and one explicit initial locale.
type AuthorCreation struct {
	commandID   identifier.ID
	profile     AuthorProfile
	translation AuthorTranslation
}

// NewAuthorCreation rejects an invalid command ID or unconstructed profile or translation.
func NewAuthorCreation(
	commandID identifier.ID, profile AuthorProfile, translation AuthorTranslation,
) (AuthorCreation, error) {
	request := AuthorCreation{commandID: commandID, profile: profile, translation: translation}
	if !request.valid() {
		return AuthorCreation{}, errAuthorCreation
	}

	return request, nil
}

// CommandID is the separately scoped client idempotency key.
func (request AuthorCreation) CommandID() identifier.ID { return request.commandID }

// Profile is the normalized locale-independent profile.
func (request AuthorCreation) Profile() AuthorProfile { return request.profile }

// Translation is the initial localized author text.
func (request AuthorCreation) Translation() AuthorTranslation { return request.translation }

// Fingerprint binds a versioned canonical encoding of the content without the separate key.
func (request AuthorCreation) Fingerprint() ([sha256.Size]byte, error) {
	if !request.valid() {
		return [sha256.Size]byte{}, errAuthorCreation
	}

	body := appendAuthorProfile([]byte("cms.author.create/v1\x00"), request.profile)
	body = appendAuthorText(body, string(request.translation.code))
	body = appendAuthorTranslationText(body, request.translation)

	return sha256.Sum256(body), nil
}

func (request AuthorCreation) valid() bool {
	return request.commandID.Valid() && request.profile.slug != "" && request.translation.name != ""
}

func appendAuthorProfile(body []byte, profile AuthorProfile) []byte {
	user := profile.userID.Bytes()
	avatar := profile.avatarID.Bytes()

	body = append(body, user[:]...)
	body = append(body, avatar[:]...)

	return appendAuthorText(body, profile.slug)
}

func appendAuthorTranslationText(body []byte, text AuthorTranslation) []byte {
	body = appendAuthorText(body, text.name)
	bio, present := text.Bio()

	if present {
		return appendAuthorText(append(body, 1), bio)
	}

	return append(body, 0)
}

func appendAuthorText(body []byte, value string) []byte {
	return append(binary.AppendUvarint(body, uint64(len(value))), value...)
}
