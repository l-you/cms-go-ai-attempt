package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errExternalLinkWrite = errors.New("invalid external link write command")

// ExternalLinkWriteAction identifies the exact operation applied to a link.
type ExternalLinkWriteAction uint8

const (
	// ExternalLinkEditTarget changes the canonical shared target.
	ExternalLinkEditTarget ExternalLinkWriteAction = 1
	// ExternalLinkEditTitle changes the title of an existing locale.
	ExternalLinkEditTitle ExternalLinkWriteAction = 2
	// ExternalLinkAddLocale creates a previously absent title scope.
	ExternalLinkAddLocale ExternalLinkWriteAction = 3
	// ExternalLinkRetire retires the link's shared identity.
	ExternalLinkRetire ExternalLinkWriteAction = 4
)

// ExternalLinkWrite holds the validated action, optimistic precondition and payload.
type ExternalLinkWrite struct {
	commandID identifier.ID
	target    ExternalLinkWriteTarget
	action    ExternalLinkWriteAction
	url       ExternalLinkTarget
	text      ExternalLinkTranslation
}

// NewExternalLinkTargetEdit changes the canonical URL against the observed shared head.
func NewExternalLinkTargetEdit(
	commandID identifier.ID, target ExternalLinkWriteTarget, url ExternalLinkTarget,
) (ExternalLinkWrite, error) {
	var noTitle ExternalLinkTranslation

	return checkedExternalLinkWrite(ExternalLinkWrite{
		commandID: commandID, target: target, action: ExternalLinkEditTarget, url: url, text: noTitle,
	})
}

// NewExternalLinkTitleEdit changes the exact title against its observed locale head.
func NewExternalLinkTitleEdit(
	commandID identifier.ID, target ExternalLinkWriteTarget, title ExternalLinkTranslation,
) (ExternalLinkWrite, error) {
	var noURL ExternalLinkTarget

	return checkedExternalLinkWrite(ExternalLinkWrite{
		commandID: commandID, target: target, action: ExternalLinkEditTitle, url: noURL, text: title,
	})
}

// NewExternalLinkLocaleAdd requires the supplied locale to be absent when applied.
func NewExternalLinkLocaleAdd(
	commandID, linkID identifier.ID, title ExternalLinkTranslation,
) (ExternalLinkWrite, error) {
	var noURL ExternalLinkTarget

	target := ExternalLinkWriteTarget{
		LinkID: linkID, Locale: title.Locale(), ExpectedRevisionID: identifier.ID{}, ExpectedVersion: 0,
	}

	return checkedExternalLinkWrite(ExternalLinkWrite{
		commandID: commandID, target: target, action: ExternalLinkAddLocale, url: noURL, text: title,
	})
}

// NewExternalLinkRetire requires the observed shared head.
func NewExternalLinkRetire(commandID identifier.ID, target ExternalLinkWriteTarget) (ExternalLinkWrite, error) {
	var (
		noURL   ExternalLinkTarget
		noTitle ExternalLinkTranslation
	)

	return checkedExternalLinkWrite(ExternalLinkWrite{
		commandID: commandID, target: target, action: ExternalLinkRetire, url: noURL, text: noTitle,
	})
}

func checkedExternalLinkWrite(command ExternalLinkWrite) (ExternalLinkWrite, error) {
	if !command.valid() {
		return ExternalLinkWrite{}, errExternalLinkWrite
	}

	return command, nil
}

// CommandID returns the separate retry key.
func (command ExternalLinkWrite) CommandID() identifier.ID { return command.commandID }

// Target returns the exact scope and precondition.
func (command ExternalLinkWrite) Target() ExternalLinkWriteTarget { return command.target }

// Action identifies the operation and corresponding payload.
func (command ExternalLinkWrite) Action() ExternalLinkWriteAction { return command.action }

// URL returns the canonical target for a target edit.
func (command ExternalLinkWrite) URL() ExternalLinkTarget { return command.url }

// Translation returns the exact title for a locale addition or edit.
func (command ExternalLinkWrite) Translation() ExternalLinkTranslation { return command.text }

// Fingerprint binds the action, scope, precondition and exact payload independently of the retry key.
func (command ExternalLinkWrite) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, errExternalLinkWrite
	}

	target := command.target
	link, head := target.LinkID.Bytes(), target.ExpectedRevisionID.Bytes()

	body := append([]byte("cms.external-link.write/v1\x00"), byte(command.action))
	body = append(body, link[:]...)
	body = append(body, head[:]...)
	body = binary.AppendVarint(body, target.ExpectedVersion)
	body = appendFingerprintText(body, string(target.Locale))

	switch command.action {
	case ExternalLinkEditTarget:
		body = appendFingerprintText(body, command.url.String())
	case ExternalLinkEditTitle, ExternalLinkAddLocale:
		body = appendFingerprintText(body, command.text.Title())
	case ExternalLinkRetire:
	}

	return sha256.Sum256(body), nil
}

func (command ExternalLinkWrite) valid() bool {
	if !command.commandID.Valid() {
		return false
	}

	target := command.target

	switch command.action {
	case ExternalLinkEditTarget:
		return target.hasSharedHead() && command.url.String() != ""
	case ExternalLinkEditTitle:
		return target.hasObservedHead() && command.matchesTitleLocale()
	case ExternalLinkAddLocale:
		return target.hasAbsentHead() && command.matchesTitleLocale()
	case ExternalLinkRetire:
		return target.hasSharedHead()
	default:
		return false
	}
}

func (target ExternalLinkWriteTarget) hasSharedHead() bool {
	return target.Locale == "" && target.hasObservedHead()
}

func (target ExternalLinkWriteTarget) hasAbsentHead() bool {
	return target.LinkID.IsV7() && target.ExpectedRevisionID == (identifier.ID{}) && target.ExpectedVersion == 0
}

func (command ExternalLinkWrite) matchesTitleLocale() bool {
	return command.target.Locale != "" && command.text.Locale() == command.target.Locale && command.text.Title() != ""
}
