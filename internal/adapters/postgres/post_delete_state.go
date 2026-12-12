package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// FindPostDeletionToken observes every draft and public head in one query.
func (reader *PostEditorReader) FindPostDeletionToken(
	ctx context.Context, postID identifier.ID,
) (content.PostDeletionToken, bool, error) {
	return readPostDeletionToken(ctx, reader.queries, postID)
}

func readPostDeletionToken(
	ctx context.Context, queries *sqlgen.Queries, postID identifier.ID,
) (content.PostDeletionToken, bool, error) {
	rows, err := queries.ReadPostDeletionHeads(ctx, authorSQLUUID(postID))
	if err != nil {
		return content.PostDeletionToken{}, false, fmt.Errorf("read post deletion state: %w", connectionError{cause: err})
	}

	if len(rows) == 0 {
		return content.PostDeletionToken{}, false, nil
	}

	state, err := decodePostDeletionState(postID, rows)
	if err != nil {
		return content.PostDeletionToken{}, false, err
	}

	token, err := state.Token()
	if err != nil {
		return content.PostDeletionToken{}, false, fmt.Errorf("derive deletion token: %w", err)
	}

	return token, true, nil
}

func decodePostDeletionState(
	postID identifier.ID, rows []sqlgen.ReadPostDeletionHeadsRow,
) (content.PostDeletionState, error) {
	first := rows[0]

	sharedDraft, err := optionalEditorID(first.SharedDraftRevisionID)
	if err != nil {
		return content.PostDeletionState{}, err
	}

	sharedPublished, err := optionalEditorID(first.SharedPublishedRevisionID)
	if err != nil {
		return content.PostDeletionState{}, err
	}

	locales := make([]content.PostDeletionLocale, 0, len(rows))

	for _, row := range rows {
		head, err := decodePostDeletionLocale(row)
		if err != nil {
			return content.PostDeletionState{}, err
		}

		locales = append(locales, head)
	}

	return content.PostDeletionState{
		PostID: postID, SharedDraftRevisionID: sharedDraft, SharedPublishedRevisionID: sharedPublished, Locales: locales,
	}, nil
}

func decodePostDeletionLocale(row sqlgen.ReadPostDeletionHeadsRow) (content.PostDeletionLocale, error) {
	code, err := locale.Parse(row.Locale)
	if err != nil {
		return content.PostDeletionLocale{}, fmt.Errorf("decode deletion locale: %w", err)
	}

	draft, err := optionalEditorID(row.DraftRevisionID)
	if err != nil {
		return content.PostDeletionLocale{}, err
	}

	published, err := optionalEditorID(row.PublishedRevisionID)
	if err != nil {
		return content.PostDeletionLocale{}, err
	}

	return content.PostDeletionLocale{Locale: code, DraftRevisionID: draft, PublishedRevisionID: published}, nil
}
