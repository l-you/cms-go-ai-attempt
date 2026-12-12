package content

import (
	"crypto/sha256"
	"errors"
	"strings"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// PostDraftSaveKind distinguishes editable autosave and manual snapshots.
type PostDraftSaveKind uint8

const (
	// PostDraftAutosave is eligible for autosave retention.
	PostDraftAutosave PostDraftSaveKind = 1
	// PostDraftManual is a retained manual save.
	PostDraftManual PostDraftSaveKind = 2
)

// ErrPostDraftCommand identifies an invalid localized draft save.
var ErrPostDraftCommand = errors.New("invalid post draft command")

// PostDraftInput is the complete replacement for one observed localized draft.
type PostDraftInput struct {
	PostID             identifier.ID
	ExpectedRevisionID identifier.ID
	Translation        PostTranslation
	Slug               string
	SEOTitle           string
	SEODescription     string
	SEOMediaID         identifier.ID
	SaveKind           PostDraftSaveKind
}

// PostDraftCommand binds one validated replacement to its separate retry key.
type PostDraftCommand struct {
	commandID identifier.ID
	input     PostDraftInput
}

// NewPostDraftCommand validates the scope, precondition and editorial payload.
func NewPostDraftCommand(commandID identifier.ID, input PostDraftInput) (PostDraftCommand, error) {
	if !validPostgresText(input.Slug) {
		return PostDraftCommand{}, ErrPostDraftCommand
	}

	input.Slug = strings.Map(authorSlugCharacter, input.Slug)

	command := PostDraftCommand{commandID: commandID, input: input}
	if !command.valid() {
		return PostDraftCommand{}, ErrPostDraftCommand
	}

	return command, nil
}

// CommandID returns the separate retry key.
func (command PostDraftCommand) CommandID() identifier.ID { return command.commandID }

// Input returns a value copy of the validated replacement.
func (command PostDraftCommand) Input() PostDraftInput { return command.input }

// Fingerprint binds the exact payload and optimistic precondition independently of the retry key.
func (command PostDraftCommand) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, ErrPostDraftCommand
	}

	input := command.input
	post, head, media := input.PostID.Bytes(), input.ExpectedRevisionID.Bytes(), input.SEOMediaID.Bytes()

	body := append([]byte("cms.post.draft.translation/v1\x00"), byte(input.SaveKind))
	body = append(body, post[:]...)
	body = append(body, head[:]...)
	body = append(body, media[:]...)
	body = appendPostLocalizedFingerprint(body, input.Translation, input.Slug, input.SEOTitle, input.SEODescription)

	return sha256.Sum256(body), nil
}

func (command PostDraftCommand) valid() bool {
	input := command.input

	return command.commandID.Valid() && input.PostID.IsV7() && input.ExpectedRevisionID.IsV7() &&
		input.Translation.Kind() != 0 && input.Slug != "" &&
		validPostSEO(input.SEOTitle, input.SEODescription, input.SEOMediaID) &&
		(input.SaveKind == PostDraftAutosave || input.SaveKind == PostDraftManual)
}

func validPostSEO(title, description string, media identifier.ID) bool {
	return validPostgresText(title) && validPostgresText(description) &&
		(media == (identifier.ID{}) || media.IsV7())
}

func appendPostLocalizedFingerprint(
	body []byte, translation PostTranslation, slug, seoTitle, seoDescription string,
) []byte {
	body = appendFingerprintText(body, string(translation.Locale()))
	body = appendFingerprintText(body, translation.Title())
	body = appendFingerprintText(body, translation.Markdown())
	body = appendFingerprintText(body, slug)
	body = appendFingerprintText(body, seoTitle)

	return appendFingerprintText(body, seoDescription)
}
