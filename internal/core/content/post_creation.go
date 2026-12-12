package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"slices"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostCreation identifies invalid initial post content or relations.
var ErrPostCreation = errors.New("invalid post creation command")

// PostCreationInput is the initial shared and exact-locale draft payload.
type PostCreationInput struct {
	Translation    PostTranslation
	Slug           string
	SEOTitle       string
	SEODescription string
	SEOMediaID     identifier.ID
	AttachmentID   identifier.ID
	AuthorIDs      []identifier.ID
	TagIDs         []identifier.ID
}

// PostCreation holds a validated command with immutable relation order.
type PostCreation struct {
	commandID identifier.ID
	input     PostCreationInput
}

// NewPostCreation validates the initial draft and takes ownership of relation values.
func NewPostCreation(commandID identifier.ID, input PostCreationInput) (PostCreation, error) {
	if !validPostgresText(input.Slug) {
		return PostCreation{}, ErrPostCreation
	}

	input.Slug = strings.Map(authorSlugCharacter, input.Slug)

	if !commandID.Valid() || !input.valid() {
		return PostCreation{}, ErrPostCreation
	}

	return PostCreation{commandID: commandID, input: input.clone()}, nil
}

// CommandID returns the separate retry key.
func (command PostCreation) CommandID() identifier.ID { return command.commandID }

// Translation returns the exact initial localized content.
func (command PostCreation) Translation() PostTranslation { return command.input.Translation }

// Locale returns the exact initial locale.
func (command PostCreation) Locale() locale.Code { return command.input.Translation.Locale() }

// Input returns the validated payload with independent relation slices.
func (command PostCreation) Input() PostCreationInput { return command.input.clone() }

// Fingerprint binds the complete initial draft independently of the retry key.
func (command PostCreation) Fingerprint() ([sha256.Size]byte, error) {
	if !command.commandID.Valid() {
		return [sha256.Size]byte{}, ErrPostCreation
	}

	input := command.input
	attachment, media := input.AttachmentID.Bytes(), input.SEOMediaID.Bytes()
	body := append([]byte("cms.post.create/v1\x00"), attachment[:]...)
	body = append(body, media[:]...)
	body = appendPostLocalizedFingerprint(body, input.Translation, input.Slug, input.SEOTitle, input.SEODescription)
	body = appendPostRelationFingerprint(body, input.AuthorIDs)
	body = appendPostRelationFingerprint(body, input.TagIDs)

	return sha256.Sum256(body), nil
}

func (input PostCreationInput) valid() bool {
	return input.Translation.Kind() != 0 && input.Slug != "" &&
		validPostSEO(input.SEOTitle, input.SEODescription, input.SEOMediaID) &&
		validPostSharedFields(input.AttachmentID, input.AuthorIDs, input.TagIDs)
}

func (input PostCreationInput) clone() PostCreationInput {
	input.AuthorIDs = slices.Clone(input.AuthorIDs)
	input.TagIDs = slices.Clone(input.TagIDs)

	return input
}

func validPostRelations(ids []identifier.ID) bool {
	seen := make(map[identifier.ID]struct{}, len(ids))

	for _, member := range ids {
		_, duplicate := seen[member]
		if !member.IsV7() || duplicate {
			return false
		}

		seen[member] = struct{}{}
	}

	return true
}

func appendPostRelationFingerprint(body []byte, ids []identifier.ID) []byte {
	body = binary.AppendUvarint(body, uint64(len(ids)))

	for _, id := range ids {
		value := id.Bytes()
		body = append(body, value[:]...)
	}

	return body
}
