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
	locales        *application.Locales
	provisioning   *application.Provisioning
	authority      *application.AuthorityManagement
	authorCreation *application.AuthorCreationService
}

func (root *resolver) Query() generated.QueryResolver {
	return &queryResolver{locales: root.locales}
}

type queryResolver struct {
	locales *application.Locales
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
