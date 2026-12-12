package content

import (
	"crypto/sha256"
	"errors"
	"slices"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// ErrPostSharedDraft identifies an invalid shared post save.
var ErrPostSharedDraft = errors.New("invalid shared post draft command")

// PostSharedDraftInput replaces the shared fields of one observed draft.
type PostSharedDraftInput struct {
	PostID             identifier.ID
	ExpectedRevisionID identifier.ID
	AttachmentID       identifier.ID
	AuthorIDs          []identifier.ID
	TagIDs             []identifier.ID
}

// PostSharedDraft binds the shared replacement to a retry key.
type PostSharedDraft struct {
	commandID identifier.ID
	input     PostSharedDraftInput
}

// NewPostSharedDraft validates the observed head and ordered relation values.
func NewPostSharedDraft(commandID identifier.ID, input PostSharedDraftInput) (PostSharedDraft, error) {
	if !commandID.Valid() || !input.PostID.IsV7() || !input.ExpectedRevisionID.IsV7() ||
		!validPostSharedFields(input.AttachmentID, input.AuthorIDs, input.TagIDs) {
		return PostSharedDraft{}, ErrPostSharedDraft
	}

	return PostSharedDraft{commandID: commandID, input: input.clone()}, nil
}

// CommandID returns the separate retry key.
func (command PostSharedDraft) CommandID() identifier.ID { return command.commandID }

// PostID returns the target post.
func (command PostSharedDraft) PostID() identifier.ID { return command.input.PostID }

// ExpectedRevisionID returns the observed shared head.
func (command PostSharedDraft) ExpectedRevisionID() identifier.ID {
	return command.input.ExpectedRevisionID
}

// Input returns the validated replacement with independent relation slices.
func (command PostSharedDraft) Input() PostSharedDraftInput { return command.input.clone() }

// Fingerprint binds the scope, optimistic precondition and complete shared replacement.
func (command PostSharedDraft) Fingerprint() ([sha256.Size]byte, error) {
	if !command.commandID.Valid() {
		return [sha256.Size]byte{}, ErrPostSharedDraft
	}

	input := command.input
	post, head, attachment := input.PostID.Bytes(), input.ExpectedRevisionID.Bytes(), input.AttachmentID.Bytes()
	body := append([]byte("cms.post.draft.shared/v1\x00"), post[:]...)
	body = append(body, head[:]...)
	body = append(body, attachment[:]...)
	body = appendPostRelationFingerprint(body, input.AuthorIDs)
	body = appendPostRelationFingerprint(body, input.TagIDs)

	return sha256.Sum256(body), nil
}

func (input PostSharedDraftInput) clone() PostSharedDraftInput {
	input.AuthorIDs = slices.Clone(input.AuthorIDs)
	input.TagIDs = slices.Clone(input.TagIDs)

	return input
}

func validPostSharedFields(attachment identifier.ID, authors, tags []identifier.ID) bool {
	return len(authors) > 0 && validPostRelations(authors) && validPostRelations(tags) &&
		(attachment == (identifier.ID{}) || attachment.IsV7())
}
