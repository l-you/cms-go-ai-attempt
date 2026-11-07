package content

import "github.com/RevoTale/cms-go/internal/core/identifier"

// TagCreation holds the shared identifier and one explicit initial locale.
type TagCreation struct {
	metadataTitleCreation[TagIdentifier, TagTranslation]
}

// NewTagCreation requires constructed tag and translation values.
func NewTagCreation(commandID identifier.ID, tag TagIdentifier, translation TagTranslation) (TagCreation, error) {
	value, err := newMetadataTitleCreation("cms.tag.create/v1\x00", commandID, tag, translation)

	return TagCreation{metadataTitleCreation: value}, err
}

// Identifier returns the exact shared tag identifier.
func (request TagCreation) Identifier() TagIdentifier { return request.shared }

// Translation returns the exact initial localized title.
func (request TagCreation) Translation() TagTranslation { return request.translation }
