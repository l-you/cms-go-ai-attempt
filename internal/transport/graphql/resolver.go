package graphql

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/transport/graphql/generated"
	"github.com/RevoTale/cms-go/internal/transport/graphql/model"
)

type resolver struct {
	authors           *application.PublicAuthors
	tags              *application.PublicTags
	adminAuthors      *application.AdminAuthors
	adminTags         *application.AdminTags
	locales           *application.Locales
	provisioning      *application.Provisioning
	authority         *application.AuthorityManagement
	authorCreation    *application.AuthorCreationService
	authorTranslation *application.AuthorTranslationService
	authorShared      *application.AuthorSharedService
	tagCreation       *application.TagCreationService
	tagWrites         *application.TagWriteService
}

func (root *resolver) Query() generated.QueryResolver {
	return &queryResolver{
		locales: root.locales, authors: root.authors, tags: root.tags,
		adminAuthors: root.adminAuthors, adminTags: root.adminTags,
	}
}

type queryResolver struct {
	authors      *application.PublicAuthors
	tags         *application.PublicTags
	adminAuthors *application.AdminAuthors
	adminTags    *application.AdminTags
	locales      *application.Locales
}

func (query *queryResolver) PublicLocales(ctx context.Context) ([]model.LocaleDefinition, error) {
	rows, err := query.locales.Public(ctx)
	if err != nil {
		return nil, fmt.Errorf("query public locales: %w", err)
	}

	result := make([]model.LocaleDefinition, 0, len(rows))

	for _, row := range rows {
		code, err := wireLocale(row.Code)
		if err != nil {
			return nil, err
		}

		result = append(result, model.LocaleDefinition{
			Code: code, DisplayName: row.DisplayName, IsDefault: row.IsDefault,
		})
	}

	return result, nil
}

type unknownLocaleError struct{}

func (unknownLocaleError) Error() string { return "unsupported locale mapping" }

func wireLocale(code locale.Code) (model.Locale, error) {
	switch code {
	case locale.English:
		return model.LocaleEnUs, nil
	case locale.Ukrainian:
		return model.LocaleUkUa, nil
	case locale.German:
		return model.LocaleDeDe, nil
	case locale.Hindi:
		return model.LocaleHiIn, nil
	case locale.Japanese:
		return model.LocaleJaJp, nil
	case locale.Russian:
		return model.LocaleRuRu, nil
	case locale.French:
		return model.LocaleFrFr, nil
	case locale.Spanish:
		return model.LocaleEsEs, nil
	default:
		return "", unknownLocaleError{}
	}
}

func coreLocale(value model.Locale) locale.Code {
	switch value {
	case model.LocaleEnUs:
		return locale.English
	case model.LocaleUkUa:
		return locale.Ukrainian
	case model.LocaleDeDe:
		return locale.German
	case model.LocaleHiIn:
		return locale.Hindi
	case model.LocaleJaJp:
		return locale.Japanese
	case model.LocaleRuRu:
		return locale.Russian
	case model.LocaleFrFr:
		return locale.French
	case model.LocaleEsEs:
		return locale.Spanish
	default:
		return ""
	}
}
