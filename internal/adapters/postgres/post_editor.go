package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// PostEditorReader reads the editor projection under the API database role.
type PostEditorReader struct{ queries *sqlgen.Queries }

// NewPostEditorReader binds the restricted SQL queries.
func NewPostEditorReader(database sqlgen.DBTX) *PostEditorReader {
	return &PostEditorReader{queries: sqlgen.New(database)}
}

// FindPostEditorDraft reads a live post and one enabled locale in one statement.
func (reader *PostEditorReader) FindPostEditorDraft(
	ctx context.Context, postID identifier.ID, code locale.Code,
) (application.PostEditorDraft, bool, error) {
	row, err := reader.queries.ReadPostEditorDraft(ctx, sqlgen.ReadPostEditorDraftParams{
		PostID: authorSQLUUID(postID), Locale: string(code),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		var absent application.PostEditorDraft

		return absent, false, nil
	}

	if err != nil {
		return application.PostEditorDraft{}, false, fmt.Errorf("query post editor draft: %w", err)
	}

	draft, err := decodePostEditorDraft(row)

	return draft, err == nil, err
}

func decodePostEditorDraft(row sqlgen.ReadPostEditorDraftRow) (application.PostEditorDraft, error) {
	shared, err := authorReadHead(row.DraftGlobalRevisionID, row.DraftGlobalSequence)
	if err != nil {
		return application.PostEditorDraft{}, err
	}

	localized, err := authorReadHead(row.DraftRevisionID, row.DraftSequence)
	if err != nil {
		return application.PostEditorDraft{}, err
	}

	sharedPublished, err := optionalEditorID(row.PublishedGlobalRevisionID)
	if err != nil {
		return application.PostEditorDraft{}, err
	}

	published, err := optionalEditorID(row.PublishedRevisionID)
	if err != nil {
		return application.PostEditorDraft{}, err
	}

	media, err := optionalEditorID(row.SeoMediaID)
	if err != nil {
		return application.PostEditorDraft{}, err
	}

	relations, err := decodePostEditorRelations(row)
	if err != nil {
		return application.PostEditorDraft{}, err
	}

	return application.PostEditorDraft{
		AuthorIDs: relations.authors, TagIDs: relations.tags, Attachment: relations.attachment,
		SharedDraft: shared, Draft: localized, SharedPublished: sharedPublished, Published: published,
		Title: row.Title, Markdown: row.Content, Slug: row.Slug, SEOMedia: media,
		SEOTitle: optionalEditorText(row.SeoTitle), SEODescription: optionalEditorText(row.SeoDescription),
	}, nil
}

func optionalEditorID(value pgtype.UUID) (identifier.ID, error) {
	if !value.Valid {
		return identifier.ID{}, nil
	}

	id, err := identifier.FromBytes(value.Bytes)
	if err != nil {
		return identifier.ID{}, fmt.Errorf("decode optional editor UUID: %w", err)
	}

	return id, nil
}

func optionalEditorText(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}

	return &value.String
}

type editorRelations struct {
	authors    []identifier.ID
	tags       []identifier.ID
	attachment identifier.ID
}

func decodePostEditorRelations(row sqlgen.ReadPostEditorDraftRow) (editorRelations, error) {
	attachment, err := optionalEditorID(row.AttachmentID)
	if err != nil {
		return editorRelations{}, err
	}

	authors, err := decodeEditorIDs(row.AuthorIds)
	if err != nil {
		return editorRelations{}, err
	}

	tags, err := decodeEditorIDs(row.TagIds)
	if err != nil {
		return editorRelations{}, err
	}

	return editorRelations{authors: authors, tags: tags, attachment: attachment}, nil
}

var errEditorRelationID = errors.New("invalid editorial draft relation ID")

func decodeEditorIDs(values []pgtype.UUID) ([]identifier.ID, error) {
	result := make([]identifier.ID, len(values))

	for index, value := range values {
		id, err := optionalEditorID(value)
		if err != nil || !id.IsV7() {
			return nil, errEditorRelationID
		}

		result[index] = id
	}

	return result, nil
}
