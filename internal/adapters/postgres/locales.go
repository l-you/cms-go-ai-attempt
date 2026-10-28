// Package postgres maps generated SQL queries to application and core contracts.
package postgres

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/adapters/postgres/sqlgen"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

// LocaleReader reads registry metadata; enabled/public filtering belongs to the application.
type LocaleReader struct {
	queries *sqlgen.Queries
}

// NewLocaleReader accepts an existing pool, connection or transaction at the adapter boundary.
func NewLocaleReader(database sqlgen.DBTX) *LocaleReader {
	return &LocaleReader{queries: sqlgen.New(database)}
}

// List returns strict domain values and propagates query cancellation.
func (reader *LocaleReader) List(ctx context.Context) ([]locale.Locale, error) {
	rows, err := reader.queries.ListLocales(ctx)
	if err != nil {
		return nil, fmt.Errorf("read locale registry: %w", err)
	}

	locales := make([]locale.Locale, 0, len(rows))

	for _, row := range rows {
		code, err := locale.Parse(row.Code)
		if err != nil {
			return nil, fmt.Errorf("map locale registry: %w", err)
		}

		locales = append(locales, locale.Locale{
			Code: code, Enabled: row.Enabled, IsDefault: row.IsDefault, DisplayName: row.DisplayName,
		})
	}

	return locales, nil
}
