package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// FindPostPublication reads all published locales in one statement, including disabled locales.
func (reader *PostEditorReader) FindPostPublication(
	ctx context.Context, postID identifier.ID,
) (application.PostPublication, bool, error) {
	rows, err := reader.queries.ReadPostPublication(ctx, authorSQLUUID(postID))
	if err != nil {
		return application.PostPublication{}, false, fmt.Errorf("query whole-post publication: %w", err)
	}

	if len(rows) == 0 {
		var absent application.PostPublication

		return absent, false, nil
	}

	shared, err := optionalEditorID(rows[0].SharedRevisionID)
	if err != nil || !shared.IsV7() || len(rows) > content.MaxPostPublicationLocales {
		return application.PostPublication{}, false, errPostWideUnpublishStore
	}

	locales := make([]application.PostPublicationLocale, 0, len(rows))

	for _, row := range rows {
		head, err := parsePublishedLocaleHead(row.Locale, row.LocaleRevisionID)
		if err != nil {
			return application.PostPublication{}, false, err
		}

		locales = append(locales, application.PostPublicationLocale{Head: head, Enabled: row.Enabled})
	}

	return application.PostPublication{SharedRevisionID: shared, Locales: locales}, true, nil
}
