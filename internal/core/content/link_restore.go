package content

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errExternalLinkRestore = errors.New("invalid external link restore command")

// ExternalLinkWriteTarget binds a link and optional exact locale to an observed head.
type ExternalLinkWriteTarget struct {
	LinkID             identifier.ID
	Locale             locale.Code
	ExpectedRevisionID identifier.ID
	ExpectedVersion    int64
}

// ExternalLinkRestoreTarget is the observed head used by a restore command.
type ExternalLinkRestoreTarget = ExternalLinkWriteTarget

// ExternalLinkRestore identifies a historical source and an optimistic precondition.
type ExternalLinkRestore struct {
	commandID identifier.ID
	target    ExternalLinkRestoreTarget
	source    identifier.ID
}

// NewExternalLinkRestore validates identifiers, scope and expected version before storage access.
func NewExternalLinkRestore(
	commandID identifier.ID, target ExternalLinkRestoreTarget, source identifier.ID,
) (ExternalLinkRestore, error) {
	command := ExternalLinkRestore{commandID: commandID, target: target, source: source}
	if !command.valid() {
		return ExternalLinkRestore{}, errExternalLinkRestore
	}

	return command, nil
}

// CommandID returns the separate client idempotency key.
func (command ExternalLinkRestore) CommandID() identifier.ID { return command.commandID }

// Target returns the scope and observed head.
func (command ExternalLinkRestore) Target() ExternalLinkRestoreTarget { return command.target }

// SourceRevisionID returns the selected immutable revision.
func (command ExternalLinkRestore) SourceRevisionID() identifier.ID { return command.source }

// Fingerprint binds scope, expected head and source independently of the command ID.
func (command ExternalLinkRestore) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, errExternalLinkRestore
	}

	target := command.target
	link, head, source := target.LinkID.Bytes(), target.ExpectedRevisionID.Bytes(), command.source.Bytes()

	body := append([]byte("cms.external-link.restore/v1\x00"), link[:]...)
	body = append(body, head[:]...)
	body = binary.AppendVarint(body, target.ExpectedVersion)
	body = appendFingerprintText(body, string(target.Locale))
	body = append(body, source[:]...)

	return sha256.Sum256(body), nil
}

func (command ExternalLinkRestore) valid() bool {
	return command.commandID.Valid() && command.source.IsV7() && command.target.hasObservedHead()
}

func (target ExternalLinkWriteTarget) hasObservedHead() bool {
	canonical, _ := locale.Parse(string(target.Locale))

	return target.LinkID.IsV7() && target.ExpectedRevisionID.IsV7() &&
		target.ExpectedVersion > 0 && canonical == target.Locale
}
