package content

import (
	"cmp"
	"crypto/sha256"
	"errors"
	"slices"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// ErrPostWideUnpublish identifies an invalid whole-post withdrawal command.
var ErrPostWideUnpublish = errors.New("invalid whole-post withdrawal command")

// MaxPostPublicationLocales bounds a post's exact locale-head set.
const MaxPostPublicationLocales = 8

// PublishedLocaleHead identifies the observed public revision of one translation.
type PublishedLocaleHead struct {
	Locale     locale.Code
	RevisionID identifier.ID
}

// PostWideUnpublish binds withdrawal to the complete observed publication.
type PostWideUnpublish struct {
	commandID        identifier.ID
	postID           identifier.ID
	sharedRevisionID identifier.ID
	observed         []PublishedLocaleHead
}

// NewPostWideUnpublish validates and canonicalizes the observed publication.
func NewPostWideUnpublish(
	commandID, postID, sharedRevisionID identifier.ID, observed []PublishedLocaleHead,
) (PostWideUnpublish, error) {
	if !commandID.Valid() || !postID.IsV7() || !sharedRevisionID.IsV7() ||
		len(observed) == 0 || len(observed) > MaxPostPublicationLocales {
		return PostWideUnpublish{}, ErrPostWideUnpublish
	}

	canonical := slices.Clone(observed)
	slices.SortFunc(canonical, func(left, right PublishedLocaleHead) int {
		return cmp.Compare(left.Locale, right.Locale)
	})

	var previous locale.Code

	for _, head := range canonical {
		_, err := locale.Parse(string(head.Locale))
		if err != nil || !head.RevisionID.IsV7() || previous == head.Locale {
			return PostWideUnpublish{}, ErrPostWideUnpublish
		}

		previous = head.Locale
	}

	return PostWideUnpublish{
		commandID: commandID, postID: postID, sharedRevisionID: sharedRevisionID, observed: canonical,
	}, nil
}

// CommandID returns the retry key.
func (command PostWideUnpublish) CommandID() identifier.ID { return command.commandID }

// PostID returns the target post.
func (command PostWideUnpublish) PostID() identifier.ID { return command.postID }

// SharedRevisionID returns the observed shared public revision.
func (command PostWideUnpublish) SharedRevisionID() identifier.ID { return command.sharedRevisionID }

// ObservedLocales returns the complete observed locale set in canonical order.
func (command PostWideUnpublish) ObservedLocales() []PublishedLocaleHead {
	return slices.Clone(command.observed)
}

// Fingerprint binds the complete observed publication independently of the retry key.
func (command PostWideUnpublish) Fingerprint() ([32]byte, error) {
	if len(command.observed) == 0 {
		return [32]byte{}, ErrPostWideUnpublish
	}

	post, shared := command.postID.Bytes(), command.sharedRevisionID.Bytes()
	body := append([]byte("cms.post.unpublish-all/v1\x00"), post[:]...)
	body = append(body, shared[:]...)

	for _, head := range command.observed {
		revision := head.RevisionID.Bytes()
		body = appendFingerprintText(body, string(head.Locale))
		body = append(body, revision[:]...)
	}

	return sha256.Sum256(body), nil
}
