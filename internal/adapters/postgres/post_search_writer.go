package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/RevoTale/cms-go/internal/adapters/markdown"
	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPostSearchProjection = errors.New("invalid post search projection")

// RefreshPostSearchProjection rebuilds an exact locale, or all locales when scope is empty.
// The caller owns transaction completion and must acquire the locale fence before any post locks.
func RefreshPostSearchProjection(
	ctx context.Context, transaction pgx.Tx, post identifier.ID, scope locale.Code,
) error {
	if transaction == nil || !post.IsV7() {
		return errPostSearchProjection
	}

	queries := sqlgen.New(transaction)

	err := queries.LockExternalLinkWriteLocales(ctx)
	if err != nil {
		return fmt.Errorf("fence search locales: %w", connectionError{cause: err})
	}

	postID := authorSQLUUID(post)
	_, err = queries.LockPostSearchProjection(ctx, postID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("lock search post: %w", connectionError{cause: err})
	}

	return refreshLockedPostSearch(ctx, queries, postID, pgtype.Text{String: string(scope), Valid: scope != ""})
}

func refreshLockedPostSearch(
	ctx context.Context, queries *sqlgen.Queries, postID pgtype.UUID, scope pgtype.Text,
) error {
	sources, err := queries.LoadPostSearchSources(ctx, sqlgen.LoadPostSearchSourcesParams{
		PostID: postID, Locale: scope,
	})
	if err != nil {
		return fmt.Errorf("load post search sources: %w", connectionError{cause: err})
	}

	for _, source := range sources {
		count, err := queries.StorePostSearchDocument(ctx, sqlgen.StorePostSearchDocumentParams{
			PostID: postID, Locale: source.Locale, SharedRevisionID: source.SharedRevisionID,
			LocaleRevisionID: source.LocaleRevisionID, BodyText: markdown.SearchText(source.Markdown),
		})
		if err != nil {
			return fmt.Errorf("store post search document: %w", connectionError{cause: err})
		}

		if count != 1 {
			return errPostSearchProjection
		}
	}

	_, err = queries.PrunePostSearchDocuments(ctx, sqlgen.PrunePostSearchDocumentsParams{
		PostID: postID, Locale: scope,
	})
	if err != nil {
		return fmt.Errorf("prune post search documents: %w", connectionError{cause: err})
	}

	return nil
}
