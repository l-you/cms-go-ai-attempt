package content

import "github.com/RevoTale/cms-go/internal/core/identifier"

// ExternalLinkCreation binds a shared target and one required initial locale.
type ExternalLinkCreation struct {
	metadataTitleCreation[ExternalLinkTarget, ExternalLinkTranslation]
}

// NewExternalLinkCreation requires constructed target and localized title values.
func NewExternalLinkCreation(
	commandID identifier.ID, target ExternalLinkTarget, translation ExternalLinkTranslation,
) (ExternalLinkCreation, error) {
	value, err := newMetadataTitleCreation("cms.external-link.create/v1\x00", commandID, target, translation)

	return ExternalLinkCreation{metadataTitleCreation: value}, err
}

// Target returns the canonical URI used for exact uniqueness.
func (request ExternalLinkCreation) Target() ExternalLinkTarget { return request.shared }

// Translation returns the exact initial localized title.
func (request ExternalLinkCreation) Translation() ExternalLinkTranslation { return request.translation }
