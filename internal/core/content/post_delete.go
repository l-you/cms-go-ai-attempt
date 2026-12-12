package content

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"slices"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostDelete identifies an invalid deletion command or editorial state.
var ErrPostDelete = errors.New("invalid post deletion command")

// PostDeletionToken binds a confirmation to one observed editorial state.
type PostDeletionToken [sha256.Size]byte

// PostDeletionLocale carries both observed heads of a translation.
type PostDeletionLocale struct {
	Locale              locale.Code
	DraftRevisionID     identifier.ID
	PublishedRevisionID identifier.ID
}

// PostDeletionState includes every locale and both shared heads of a live post.
type PostDeletionState struct {
	PostID                    identifier.ID
	SharedDraftRevisionID     identifier.ID
	SharedPublishedRevisionID identifier.ID
	Locales                   []PostDeletionLocale
}

// Token produces a canonical snapshot identity for optimistic deletion.
func (state PostDeletionState) Token() (PostDeletionToken, error) {
	if !state.PostID.IsV7() || !state.SharedDraftRevisionID.IsV7() ||
		!validOptionalPostRevision(state.SharedPublishedRevisionID) ||
		len(state.Locales) == 0 || len(state.Locales) > MaxPostPublicationLocales {
		return PostDeletionToken{}, ErrPostDelete
	}

	locales := slices.Clone(state.Locales)
	slices.SortFunc(locales, func(left, right PostDeletionLocale) int {
		return cmp.Compare(left.Locale, right.Locale)
	})

	post := state.PostID.Bytes()
	draft := state.SharedDraftRevisionID.Bytes()
	published := state.SharedPublishedRevisionID.Bytes()

	body := append([]byte("cms.post.delete-state/v1\x00"), post[:]...)
	body = append(body, draft[:]...)
	body = append(body, published[:]...)

	var previous locale.Code

	for _, current := range locales {
		if !current.valid(previous, state.SharedPublishedRevisionID) {
			return PostDeletionToken{}, ErrPostDelete
		}

		body = current.appendTo(body)
		previous = current.Locale
	}

	return sha256.Sum256(body), nil
}

func (current PostDeletionLocale) valid(previous locale.Code, sharedPublished identifier.ID) bool {
	_, err := locale.Parse(string(current.Locale))

	return err == nil && previous != current.Locale && current.DraftRevisionID.IsV7() &&
		validOptionalPostRevision(current.PublishedRevisionID) &&
		(!current.PublishedRevisionID.Valid() || sharedPublished.IsV7())
}

func (current PostDeletionLocale) appendTo(body []byte) []byte {
	draft, published := current.DraftRevisionID.Bytes(), current.PublishedRevisionID.Bytes()
	body = appendFingerprintText(body, string(current.Locale))
	body = append(body, draft[:]...)

	return append(body, published[:]...)
}

func validOptionalPostRevision(id identifier.ID) bool {
	return id == (identifier.ID{}) || id.IsV7()
}

// PostDelete binds an idempotent delete to a confirmed editorial state.
type PostDelete struct {
	commandID identifier.ID
	postID    identifier.ID
	expected  PostDeletionToken
}

// NewPostDelete validates a deletion command before opening its transaction.
func NewPostDelete(commandID, postID identifier.ID, expected PostDeletionToken) (PostDelete, error) {
	if !commandID.Valid() || !postID.IsV7() || expected == (PostDeletionToken{}) {
		return PostDelete{}, ErrPostDelete
	}

	return PostDelete{commandID: commandID, postID: postID, expected: expected}, nil
}

// CommandID returns the independent idempotency key.
func (command PostDelete) CommandID() identifier.ID { return command.commandID }

// PostID returns the target post.
func (command PostDelete) PostID() identifier.ID { return command.postID }

// ExpectedState returns the revision snapshot accepted by the editor.
func (command PostDelete) ExpectedState() PostDeletionToken { return command.expected }

// Fingerprint binds the target and confirmed state independently of the retry key.
func (command PostDelete) Fingerprint() ([32]byte, error) {
	if command.expected == (PostDeletionToken{}) {
		return [32]byte{}, ErrPostDelete
	}

	post := command.postID.Bytes()
	body := append([]byte("cms.post.delete/v1\x00"), post[:]...)
	body = append(body, command.expected[:]...)

	return sha256.Sum256(body), nil
}
