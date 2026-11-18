package media

import (
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// TranslationAction identifies the closed set of editorial media text commands.
type TranslationAction int16

// Editorial media transition codes match the database command domain.
const (
	TranslationAdd     TranslationAction = 1
	TranslationEdit    TranslationAction = 2
	TranslationRestore TranslationAction = 3
)

// ErrInvalidTranslationCommand identifies an invalid scope, version, text or restore source.
var ErrInvalidTranslationCommand = errors.New("invalid media translation command")

// TranslationCommand binds one command identity to an exact locale and optimistic version.
type TranslationCommand struct {
	id               identifier.ID
	mediaID          identifier.ID
	locale           locale.Code
	expectedVersion  int64
	expectedRevision identifier.ID
	action           TranslationAction
	text             LocalizedText
	source           identifier.ID
}

// NewAddTranslation creates the first editorial snapshot in an absent locale.
func NewAddTranslation(
	id, mediaID identifier.ID, code locale.Code, text LocalizedText,
) (TranslationCommand, error) {
	return checkedTranslation(TranslationCommand{
		id: id, mediaID: mediaID, locale: code, expectedVersion: 0,
		expectedRevision: identifier.ID{}, action: TranslationAdd,
		text: text, source: identifier.ID{},
	})
}

// NewEditTranslation replaces the exact locale text at the expected head version.
func NewEditTranslation(
	id, mediaID identifier.ID, code locale.Code, expected int64, revision identifier.ID, text LocalizedText,
) (TranslationCommand, error) {
	return checkedTranslation(TranslationCommand{
		id: id, mediaID: mediaID, locale: code, expectedVersion: expected,
		expectedRevision: revision, action: TranslationEdit,
		text: text, source: identifier.ID{},
	})
}

// NewRestoreTranslation selects one immutable snapshot from the same scope.
func NewRestoreTranslation(
	id, mediaID identifier.ID, code locale.Code, expected int64, revision, source identifier.ID,
) (TranslationCommand, error) {
	var absent LocalizedText

	return checkedTranslation(TranslationCommand{
		id: id, mediaID: mediaID, locale: code, expectedVersion: expected,
		expectedRevision: revision, action: TranslationRestore, text: absent, source: source,
	})
}

func checkedTranslation(command TranslationCommand) (TranslationCommand, error) {
	if !command.Valid() {
		return TranslationCommand{}, ErrInvalidTranslationCommand
	}

	return command, nil
}

// Valid rejects unconstructed commands and invalid action-specific values.
func (command TranslationCommand) Valid() bool {
	if !command.id.Valid() || !command.mediaID.IsV7() {
		return false
	}

	_, err := locale.Parse(string(command.locale))

	return err == nil && command.validTransition()
}

// ID returns the actor-scoped command identifier.
func (command TranslationCommand) ID() identifier.ID { return command.id }

// MediaID returns the live media subject identifier.
func (command TranslationCommand) MediaID() identifier.ID { return command.mediaID }

// Locale returns the exact locale.
func (command TranslationCommand) Locale() locale.Code { return command.locale }

// ExpectedVersion returns zero for an absent locale or the expected current version.
func (command TranslationCommand) ExpectedVersion() int64 { return command.expectedVersion }

// ExpectedRevisionID returns the expected head or zero for the first snapshot in a locale.
func (command TranslationCommand) ExpectedRevisionID() identifier.ID { return command.expectedRevision }

// Action identifies the command's transition.
func (command TranslationCommand) Action() TranslationAction { return command.action }

// Text returns the supplied replacement, or zero text for restores.
func (command TranslationCommand) Text() LocalizedText { return command.text }

// SourceRevisionID returns the exact source for restores, or a zero identifier.
func (command TranslationCommand) SourceRevisionID() identifier.ID { return command.source }

func (command TranslationCommand) validTransition() bool {
	if command.action != TranslationAdd && (command.expectedVersion < 1 || !command.expectedRevision.IsV7()) {
		return false
	}

	switch command.action {
	case TranslationAdd:
		return command.expectedVersion == 0 && command.expectedRevision == (identifier.ID{}) && command.text.Alt() != ""
	case TranslationEdit:
		return command.text.Alt() != ""
	case TranslationRestore:
		return command.source.IsV7()
	default:
		return false
	}
}
