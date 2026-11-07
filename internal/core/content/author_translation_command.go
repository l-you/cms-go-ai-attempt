package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errAuthorTranslationCommand = errors.New("invalid author translation command")

// AuthorTranslationAction distinguishes the operations on an author's localized head.
type AuthorTranslationAction uint8

const (
	// AuthorTranslationEdit writes explicit localized text.
	AuthorTranslationEdit AuthorTranslationAction = 1
	// AuthorTranslationRestore copies an immutable snapshot in the same locale.
	AuthorTranslationRestore AuthorTranslationAction = 2
	// AuthorTranslationAdd creates the first revision for an absent locale.
	AuthorTranslationAdd AuthorTranslationAction = 3
)

// AuthorTranslationTarget identifies the exact scope and the head the editor has seen.
type AuthorTranslationTarget struct {
	AuthorID           identifier.ID
	Locale             locale.Code
	ExpectedRevisionID identifier.ID
	ExpectedVersion    int64
}

// AuthorTranslationCommand stores one validated localized author command.
type AuthorTranslationCommand struct {
	commandID        identifier.ID
	target           AuthorTranslationTarget
	action           AuthorTranslationAction
	translation      AuthorTranslation
	sourceRevisionID identifier.ID
}

// NewAuthorTranslationEdit requires a constructed translation in the target locale.
func NewAuthorTranslationEdit(
	commandID identifier.ID, target AuthorTranslationTarget, translation AuthorTranslation,
) (AuthorTranslationCommand, error) {
	var noSource identifier.ID

	command := AuthorTranslationCommand{
		commandID: commandID, target: target, action: AuthorTranslationEdit,
		translation: translation, sourceRevisionID: noSource,
	}
	if !command.valid() {
		return AuthorTranslationCommand{}, errAuthorTranslationCommand
	}

	return command, nil
}

// NewAuthorTranslationRestore selects the immutable source by its revision UUID.
func NewAuthorTranslationRestore(
	commandID identifier.ID, target AuthorTranslationTarget, sourceRevisionID identifier.ID,
) (AuthorTranslationCommand, error) {
	var noText AuthorTranslation

	command := AuthorTranslationCommand{
		commandID: commandID, target: target, action: AuthorTranslationRestore,
		translation: noText, sourceRevisionID: sourceRevisionID,
	}
	if !command.valid() {
		return AuthorTranslationCommand{}, errAuthorTranslationCommand
	}

	return command, nil
}

// NewAuthorTranslationAdd requires a live author and an absent head for the text's exact locale.
func NewAuthorTranslationAdd(
	commandID, authorID identifier.ID, translation AuthorTranslation,
) (AuthorTranslationCommand, error) {
	var absent identifier.ID

	command := AuthorTranslationCommand{
		commandID: commandID, action: AuthorTranslationAdd, translation: translation, sourceRevisionID: absent,
		target: AuthorTranslationTarget{
			AuthorID: authorID, Locale: translation.Locale(), ExpectedRevisionID: absent, ExpectedVersion: 0,
		},
	}
	if !command.valid() {
		return AuthorTranslationCommand{}, errAuthorTranslationCommand
	}

	return command, nil
}

// CommandID is the separately scoped client idempotency key.
func (command AuthorTranslationCommand) CommandID() identifier.ID { return command.commandID }

// Target returns the exact author, locale and optimistic precondition.
func (command AuthorTranslationCommand) Target() AuthorTranslationTarget { return command.target }

// Action identifies the operation.
func (command AuthorTranslationCommand) Action() AuthorTranslationAction { return command.action }

// Translation returns the validated text for an add or edit.
func (command AuthorTranslationCommand) Translation() AuthorTranslation { return command.translation }

// SourceRevisionID returns the immutable source ID for a restore.
func (command AuthorTranslationCommand) SourceRevisionID() identifier.ID {
	return command.sourceRevisionID
}

// Fingerprint binds the operation, expected head and exact payload without the separate command ID.
func (command AuthorTranslationCommand) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, errAuthorTranslationCommand
	}

	author := command.target.AuthorID.Bytes()
	revision := command.target.ExpectedRevisionID.Bytes()
	body := append([]byte("cms.author.translation/v1\x00"), byte(command.action))
	body = append(body, author[:]...)
	body = append(body, revision[:]...)
	body = binary.AppendVarint(body, command.target.ExpectedVersion)
	body = appendFingerprintText(body, string(command.target.Locale))

	if command.action == AuthorTranslationRestore {
		source := command.sourceRevisionID.Bytes()
		body = append(body, source[:]...)
	} else {
		body = appendAuthorTranslationText(body, command.translation)
	}

	return sha256.Sum256(body), nil
}

func (command AuthorTranslationCommand) valid() bool {
	target := command.target

	_, err := locale.Parse(string(target.Locale))

	return err == nil && command.commandID.Valid() && target.AuthorID.IsV7() && command.validAction()
}

func (command AuthorTranslationCommand) validAction() bool {
	target := command.target
	hasText := command.translation.name != "" && command.translation.code == target.Locale

	switch command.action {
	case AuthorTranslationAdd:
		return target.ExpectedRevisionID == (identifier.ID{}) && target.ExpectedVersion == 0 && hasText
	case AuthorTranslationEdit:
		return target.hasHead() && hasText
	case AuthorTranslationRestore:
		return target.hasHead() && command.sourceRevisionID.IsV7()
	default:
		return false
	}
}

func (target AuthorTranslationTarget) hasHead() bool {
	return target.ExpectedRevisionID.IsV7() && target.ExpectedVersion > 0
}
