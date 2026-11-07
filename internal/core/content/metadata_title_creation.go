package content

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errMetadataTitleCreation = errors.New("invalid metadata title creation")

type metadataTitle interface {
	Locale() locale.Code
	Title() string
}

type metadataTitleCreation[S interface{ String() string }, T metadataTitle] struct {
	commandID   identifier.ID
	shared      S
	translation T
	domain      string
}

func newMetadataTitleCreation[S interface{ String() string }, T metadataTitle](
	domain string, commandID identifier.ID, shared S, translation T,
) (metadataTitleCreation[S, T], error) {
	request := metadataTitleCreation[S, T]{
		commandID: commandID, shared: shared, translation: translation, domain: domain,
	}
	if !request.valid() {
		return metadataTitleCreation[S, T]{}, errMetadataTitleCreation
	}

	return request, nil
}

// CommandID is the separately scoped client idempotency key.
func (request metadataTitleCreation[S, T]) CommandID() identifier.ID { return request.commandID }

// Fingerprint binds the versioned command domain, canonical shared key, exact locale and title.
func (request metadataTitleCreation[S, T]) Fingerprint() ([sha256.Size]byte, error) {
	if !request.valid() {
		return [sha256.Size]byte{}, errMetadataTitleCreation
	}

	body := appendFingerprintText([]byte(request.domain), request.shared.String())
	body = appendFingerprintText(body, string(request.translation.Locale()))
	body = appendFingerprintText(body, request.translation.Title())

	return sha256.Sum256(body), nil
}

func (request metadataTitleCreation[S, T]) valid() bool {
	return request.commandID.Valid() && request.domain != "" &&
		request.shared.String() != "" && request.translation.Title() != ""
}
