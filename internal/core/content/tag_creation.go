package content

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errTagCreation = errors.New("invalid tag creation")

// TagCreation holds the shared identifier and one explicit initial locale.
type TagCreation struct {
	commandID   identifier.ID
	tag         TagIdentifier
	translation TagTranslation
}

// NewTagCreation requires constructed tag and translation values.
func NewTagCreation(commandID identifier.ID, tag TagIdentifier, translation TagTranslation) (TagCreation, error) {
	request := TagCreation{commandID: commandID, tag: tag, translation: translation}
	if !request.valid() {
		return TagCreation{}, errTagCreation
	}

	return request, nil
}

// CommandID is the separately scoped client idempotency key.
func (request TagCreation) CommandID() identifier.ID { return request.commandID }

// Identifier returns the exact shared tag identifier.
func (request TagCreation) Identifier() TagIdentifier { return request.tag }

// Translation returns the initial localized title.
func (request TagCreation) Translation() TagTranslation { return request.translation }

// Fingerprint binds the identifier, exact locale and title without the command ID.
func (request TagCreation) Fingerprint() ([sha256.Size]byte, error) {
	if !request.valid() {
		return [sha256.Size]byte{}, errTagCreation
	}

	body := []byte("cms.tag.create/v1\x00")
	body = appendFingerprintText(body, request.tag.value)
	body = appendFingerprintText(body, string(request.translation.code))
	body = appendFingerprintText(body, request.translation.title)

	return sha256.Sum256(body), nil
}

func (request TagCreation) valid() bool {
	return request.commandID.Valid() && request.tag.value != "" && request.translation.title != ""
}
