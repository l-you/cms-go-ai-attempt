package content

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostUnpublish identifies an invalid locale unpublication command.
var ErrPostUnpublish = errors.New("invalid post unpublication command")

// PostUnpublishTarget binds unpublication to the observed public snapshot.
type PostUnpublishTarget struct {
	PostID           identifier.ID
	SharedRevisionID identifier.ID
	LocaleRevisionID identifier.ID
	Locale           locale.Code
}

// PostUnpublish identifies one optimistic locale withdrawal and its retry key.
type PostUnpublish struct {
	commandID identifier.ID
	target    PostUnpublishTarget
}

// NewPostUnpublish validates the scope before transactional work.
func NewPostUnpublish(commandID identifier.ID, target PostUnpublishTarget) (PostUnpublish, error) {
	command := PostUnpublish{commandID: commandID, target: target}
	if !command.valid() {
		return PostUnpublish{}, ErrPostUnpublish
	}

	return command, nil
}

// CommandID returns the separate client retry key.
func (command PostUnpublish) CommandID() identifier.ID { return command.commandID }

// Target returns the exact locale and observed public heads.
func (command PostUnpublish) Target() PostUnpublishTarget { return command.target }

// Fingerprint binds both observed public heads independently of the retry key.
func (command PostUnpublish) Fingerprint() ([32]byte, error) {
	if !command.valid() {
		return [32]byte{}, ErrPostUnpublish
	}

	target := command.target
	post, shared, localized := target.PostID.Bytes(), target.SharedRevisionID.Bytes(), target.LocaleRevisionID.Bytes()
	body := append([]byte("cms.post.unpublish/v1\x00"), post[:]...)
	body = append(body, shared[:]...)
	body = append(body, localized[:]...)
	body = appendFingerprintText(body, string(target.Locale))

	return sha256.Sum256(body), nil
}

func (command PostUnpublish) valid() bool {
	target := command.target
	canonical, _ := locale.Parse(string(target.Locale))

	return command.commandID.Valid() && target.PostID.IsV7() && target.SharedRevisionID.IsV7() &&
		target.LocaleRevisionID.IsV7() && canonical != ""
}
