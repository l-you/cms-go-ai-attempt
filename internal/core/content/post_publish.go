package content

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostPublish identifies an invalid publication command.
var ErrPostPublish = errors.New("invalid post publication command")

// PostPublishMode describes whether publication advances the shared head.
type PostPublishMode uint8

const (
	// PublishLocaleOnly retains the previously published shared revision.
	PublishLocaleOnly PostPublishMode = 1
	// PublishLocaleAndShared advances both requested revision pointers.
	PublishLocaleAndShared PostPublishMode = 2
)

// PostPublishTarget binds publication to the draft heads the editor observed.
type PostPublishTarget struct {
	PostID           identifier.ID
	SharedRevisionID identifier.ID
	LocaleRevisionID identifier.ID
	Locale           locale.Code
	Mode             PostPublishMode
}

// PostPublish identifies one optimistic publication and its retry key.
type PostPublish struct {
	commandID identifier.ID
	target    PostPublishTarget
}

// NewPostPublish validates the scope before transactional work.
func NewPostPublish(commandID identifier.ID, target PostPublishTarget) (PostPublish, error) {
	command := PostPublish{commandID: commandID, target: target}
	if !command.valid() {
		return PostPublish{}, ErrPostPublish
	}

	return command, nil
}

// CommandID returns the separate client retry key.
func (command PostPublish) CommandID() identifier.ID { return command.commandID }

// Target returns the observed heads, exact locale and publication mode.
func (command PostPublish) Target() PostPublishTarget { return command.target }

// Fingerprint binds both heads and the mode independently of the retry key.
func (command PostPublish) Fingerprint() ([32]byte, error) {
	if !command.valid() {
		return [32]byte{}, ErrPostPublish
	}

	target := command.target
	post, shared, localized := target.PostID.Bytes(), target.SharedRevisionID.Bytes(), target.LocaleRevisionID.Bytes()
	body := append([]byte("cms.post.publish/v1\x00"), post[:]...)
	body = append(body, shared[:]...)
	body = append(body, localized[:]...)
	body = appendFingerprintText(body, string(target.Locale))
	body = append(body, byte(target.Mode))

	return sha256.Sum256(body), nil
}

func (command PostPublish) valid() bool {
	target := command.target
	canonical, _ := locale.Parse(string(target.Locale))

	return command.commandID.Valid() && target.PostID.IsV7() && target.SharedRevisionID.IsV7() &&
		target.LocaleRevisionID.IsV7() && canonical != "" &&
		(target.Mode == PublishLocaleOnly || target.Mode == PublishLocaleAndShared)
}
