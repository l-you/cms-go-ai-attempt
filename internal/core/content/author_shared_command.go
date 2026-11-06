package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errAuthorSharedCommand = errors.New("invalid shared author command")

// AuthorSharedAction identifies the operation on the shared author head.
type AuthorSharedAction uint8

const (
	// AuthorSharedEdit replaces the shared editable fields.
	AuthorSharedEdit AuthorSharedAction = 1
	// AuthorSharedRestore copies an immutable shared snapshot of the same author.
	AuthorSharedRestore AuthorSharedAction = 2
	// AuthorSharedRetire records the author's retirement.
	AuthorSharedRetire AuthorSharedAction = 3
)

// AuthorSharedTarget identifies the author and the shared head observed by the editor.
type AuthorSharedTarget struct {
	AuthorID           identifier.ID
	ExpectedRevisionID identifier.ID
	ExpectedVersion    int64
}

// AuthorSharedCommand stores a validated shared edit, restore, or retirement.
type AuthorSharedCommand struct {
	commandID        identifier.ID
	target           AuthorSharedTarget
	action           AuthorSharedAction
	profile          AuthorProfile
	sourceRevisionID identifier.ID
}

// NewAuthorSharedEdit binds a constructed shared profile to the expected head.
func NewAuthorSharedEdit(
	commandID identifier.ID, target AuthorSharedTarget, profile AuthorProfile,
) (AuthorSharedCommand, error) {
	return newAuthorSharedCommand(commandID, target, AuthorSharedEdit, profile, identifier.ID{})
}

// NewAuthorSharedRestore selects the immutable source by its shared revision UUID.
func NewAuthorSharedRestore(
	commandID identifier.ID, target AuthorSharedTarget, sourceRevisionID identifier.ID,
) (AuthorSharedCommand, error) {
	var noProfile AuthorProfile

	return newAuthorSharedCommand(commandID, target, AuthorSharedRestore, noProfile, sourceRevisionID)
}

// NewAuthorSharedRetire binds retirement to the exact shared head.
func NewAuthorSharedRetire(commandID identifier.ID, target AuthorSharedTarget) (AuthorSharedCommand, error) {
	var noProfile AuthorProfile

	return newAuthorSharedCommand(commandID, target, AuthorSharedRetire, noProfile, identifier.ID{})
}

func newAuthorSharedCommand(
	commandID identifier.ID, target AuthorSharedTarget, action AuthorSharedAction,
	profile AuthorProfile, sourceRevisionID identifier.ID,
) (AuthorSharedCommand, error) {
	command := AuthorSharedCommand{
		commandID: commandID, target: target, action: action, profile: profile, sourceRevisionID: sourceRevisionID,
	}
	if !command.valid() {
		return AuthorSharedCommand{}, errAuthorSharedCommand
	}

	return command, nil
}

// CommandID is the separately scoped client idempotency key.
func (command AuthorSharedCommand) CommandID() identifier.ID { return command.commandID }

// Target returns the exact author and expected shared head.
func (command AuthorSharedCommand) Target() AuthorSharedTarget { return command.target }

// Action identifies the operation.
func (command AuthorSharedCommand) Action() AuthorSharedAction { return command.action }

// Profile returns the validated profile for a shared edit.
func (command AuthorSharedCommand) Profile() AuthorProfile { return command.profile }

// SourceRevisionID returns the immutable source ID for a shared restore.
func (command AuthorSharedCommand) SourceRevisionID() identifier.ID { return command.sourceRevisionID }

// Fingerprint binds the action, expected shared head and payload without the separate command ID.
func (command AuthorSharedCommand) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, errAuthorSharedCommand
	}

	author := command.target.AuthorID.Bytes()
	revision := command.target.ExpectedRevisionID.Bytes()
	body := append([]byte("cms.author.shared/v1\x00"), byte(command.action))
	body = append(body, author[:]...)
	body = append(body, revision[:]...)
	body = binary.AppendVarint(body, command.target.ExpectedVersion)

	switch command.action {
	case AuthorSharedEdit:
		body = appendAuthorProfile(body, command.profile)
	case AuthorSharedRestore:
		source := command.sourceRevisionID.Bytes()
		body = append(body, source[:]...)
	case AuthorSharedRetire:
	}

	return sha256.Sum256(body), nil
}

func (command AuthorSharedCommand) valid() bool {
	target := command.target
	if !command.commandID.Valid() || !target.AuthorID.IsV7() ||
		!target.ExpectedRevisionID.IsV7() || target.ExpectedVersion < 1 {
		return false
	}

	switch command.action {
	case AuthorSharedEdit:
		return command.profile.slug != ""
	case AuthorSharedRestore:
		return command.sourceRevisionID.IsV7()
	case AuthorSharedRetire:
		return true
	default:
		return false
	}
}
