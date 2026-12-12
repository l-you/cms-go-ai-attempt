package content

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostRestore identifies an invalid restore command.
var ErrPostRestore = errors.New("invalid post restore command")

// PostRestoreTarget selects a retained source and observed draft in one post scope.
type PostRestoreTarget struct {
	PostID             identifier.ID
	ExpectedRevisionID identifier.ID
	SourceRevisionID   identifier.ID
	Locale             locale.Code
}

// PostRestore identifies an optimistic restore and its retry key.
type PostRestore struct {
	commandID identifier.ID
	target    PostRestoreTarget
}

// NewPostRestore validates the post, revision IDs and optional exact locale.
func NewPostRestore(commandID identifier.ID, target PostRestoreTarget) (PostRestore, error) {
	command := PostRestore{commandID: commandID, target: target}
	if !command.valid() {
		return PostRestore{}, ErrPostRestore
	}

	return command, nil
}

// CommandID returns the actor-scoped retry key.
func (command PostRestore) CommandID() identifier.ID { return command.commandID }

// Target returns the source and observed draft in the requested scope.
func (command PostRestore) Target() PostRestoreTarget { return command.target }

// Fingerprint binds the scope, expected draft and immutable source independently of the retry key.
func (command PostRestore) Fingerprint() ([sha256.Size]byte, error) {
	if !command.valid() {
		return [sha256.Size]byte{}, ErrPostRestore
	}

	target := command.target
	post, head, source := target.PostID.Bytes(), target.ExpectedRevisionID.Bytes(), target.SourceRevisionID.Bytes()
	body := append([]byte("cms.post.restore/v1\x00"), post[:]...)
	body = append(body, head[:]...)
	body = append(body, source[:]...)
	body = appendFingerprintText(body, string(target.Locale))

	return sha256.Sum256(body), nil
}

func (command PostRestore) valid() bool {
	target := command.target
	canonical, _ := locale.Parse(string(target.Locale))

	return command.commandID.Valid() && target.PostID.IsV7() && target.ExpectedRevisionID.IsV7() &&
		target.SourceRevisionID.IsV7() && target.Locale == canonical
}
