package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errTagWrite = errors.New("invalid tag write command")

// TagWriteAction identifies the operation within an explicit tag scope.
type TagWriteAction uint8

const (
	// TagEdit writes explicit shared or localized fields.
	TagEdit TagWriteAction = 1
	// TagRestore copies an immutable snapshot in the same scope.
	TagRestore TagWriteAction = 2
	// TagRetire retires the shared tag identity.
	TagRetire TagWriteAction = 3
	// TagAddLocale requires an absent localized head.
	TagAddLocale TagWriteAction = 4
)

// TagWriteTarget binds a command to a tag and an expected head. Empty locale means shared scope.
type TagWriteTarget struct {
	TagID              identifier.ID
	Locale             locale.Code
	ExpectedRevisionID identifier.ID
	ExpectedVersion    int64
}

// Shared reports whether the target selects the locale-independent identifier and retirement state.
func (target TagWriteTarget) Shared() bool { return target.Locale == "" }

// TagWriteCommand holds validated fields for one scoped write.
type TagWriteCommand struct {
	commandID identifier.ID
	target    TagWriteTarget
	action    TagWriteAction
	tag       TagIdentifier
	text      TagTranslation
	source    identifier.ID
}

// NewTagIdentifierEdit requires the shared scope and a constructed identifier.
func NewTagIdentifierEdit(
	commandID identifier.ID, target TagWriteTarget, tag TagIdentifier,
) (TagWriteCommand, error) {
	var noText TagTranslation

	if !target.Shared() {
		return TagWriteCommand{}, errTagWrite
	}

	return newTagWrite(commandID, target, TagEdit, tag, noText, identifier.ID{})
}

// NewTagTitleEdit requires an existing head in the text's exact locale.
func NewTagTitleEdit(
	commandID identifier.ID, target TagWriteTarget, text TagTranslation,
) (TagWriteCommand, error) {
	var noTag TagIdentifier

	if target.Shared() {
		return TagWriteCommand{}, errTagWrite
	}

	return newTagWrite(commandID, target, TagEdit, noTag, text, identifier.ID{})
}

// NewTagLocaleAdd creates the first revision of the text's locale on an existing tag.
func NewTagLocaleAdd(commandID, tagID identifier.ID, text TagTranslation) (TagWriteCommand, error) {
	var noTag TagIdentifier

	target := TagWriteTarget{TagID: tagID, Locale: text.Locale(), ExpectedRevisionID: identifier.ID{}, ExpectedVersion: 0}

	return newTagWrite(commandID, target, TagAddLocale, noTag, text, identifier.ID{})
}

// NewTagRestore selects an immutable revision in the target's shared or localized scope.
func NewTagRestore(
	commandID identifier.ID, target TagWriteTarget, source identifier.ID,
) (TagWriteCommand, error) {
	var noTag TagIdentifier

	var noText TagTranslation

	return newTagWrite(commandID, target, TagRestore, noTag, noText, source)
}

// NewTagRetire requires an observed shared head.
func NewTagRetire(commandID identifier.ID, target TagWriteTarget) (TagWriteCommand, error) {
	var noTag TagIdentifier

	var noText TagTranslation

	return newTagWrite(commandID, target, TagRetire, noTag, noText, identifier.ID{})
}

func newTagWrite(
	commandID identifier.ID, target TagWriteTarget, action TagWriteAction,
	tag TagIdentifier, text TagTranslation, source identifier.ID,
) (TagWriteCommand, error) {
	command := TagWriteCommand{commandID: commandID, target: target, action: action, tag: tag, text: text, source: source}
	if !command.valid() {
		return TagWriteCommand{}, errTagWrite
	}

	return command, nil
}

// CommandID returns the separately scoped client idempotency key.
func (command TagWriteCommand) CommandID() identifier.ID { return command.commandID }

// Target returns the exact scope and optimistic precondition.
func (command TagWriteCommand) Target() TagWriteTarget { return command.target }

// Action identifies the scoped operation.
func (command TagWriteCommand) Action() TagWriteAction { return command.action }

// Identifier returns the shared edit payload.
func (command TagWriteCommand) Identifier() TagIdentifier { return command.tag }

// Translation returns the localized edit or addition payload.
func (command TagWriteCommand) Translation() TagTranslation { return command.text }

// SourceRevisionID returns the immutable restore source.
func (command TagWriteCommand) SourceRevisionID() identifier.ID { return command.source }

// Fingerprint binds scope, action, expected head and payload without the separate command ID.
func (command TagWriteCommand) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, errTagWrite
	}

	target := command.target
	tag, head := target.TagID.Bytes(), target.ExpectedRevisionID.Bytes()

	body := append([]byte("cms.tag.write/v1\x00"), byte(command.action))
	body = append(body, tag[:]...)
	body = append(body, head[:]...)
	body = binary.AppendVarint(body, target.ExpectedVersion)
	body = appendFingerprintText(body, string(target.Locale))

	switch command.action {
	case TagEdit:
		if target.Shared() {
			body = appendFingerprintText(body, command.tag.value)
		} else {
			body = appendFingerprintText(body, command.text.title)
		}
	case TagAddLocale:
		body = appendFingerprintText(body, command.text.title)
	case TagRestore:
		source := command.source.Bytes()
		body = append(body, source[:]...)
	case TagRetire:
	}

	return sha256.Sum256(body), nil
}

func (command TagWriteCommand) valid() bool {
	if !command.commandID.Valid() || !command.target.valid(command.action) {
		return false
	}

	switch command.action {
	case TagEdit:
		if command.target.Shared() {
			return command.tag.value != ""
		}

		return command.validText()
	case TagAddLocale:
		return command.validText()
	case TagRestore:
		return command.source.IsV7()
	case TagRetire:
		return command.target.Shared()
	default:
		return false
	}
}

func (command TagWriteCommand) validText() bool {
	return command.text.title != "" && command.text.code == command.target.Locale
}

func (target TagWriteTarget) valid(action TagWriteAction) bool {
	if !target.TagID.IsV7() {
		return false
	}

	if !target.Shared() {
		_, err := locale.Parse(string(target.Locale))
		if err != nil {
			return false
		}
	}

	if action == TagAddLocale {
		return !target.Shared() && target.ExpectedRevisionID == (identifier.ID{}) && target.ExpectedVersion == 0
	}

	return target.ExpectedRevisionID.IsV7() && target.ExpectedVersion > 0
}
