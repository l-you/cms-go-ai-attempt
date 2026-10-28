// Package application owns use cases and ports independent of transport and storage adapters.
package application

import (
	"context"
	"fmt"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

// LocaleStore is the narrow registry read port implemented by storage adapters.
type LocaleStore interface {
	List(ctx context.Context) ([]locale.Locale, error)
}

// Locales owns public locale visibility policy.
type Locales struct {
	store LocaleStore
}

// NewLocales composes a use case with its explicit storage port.
func NewLocales(store LocaleStore) *Locales { return &Locales{store: store} }

// Public exposes only enabled registry entries, preserving configured display order.
func (service *Locales) Public(ctx context.Context) ([]locale.Locale, error) {
	rows, err := service.store.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list public locales: %w", err)
	}

	visible := make([]locale.Locale, 0, len(rows))

	for _, row := range rows {
		if row.Enabled {
			visible = append(visible, row)
		}
	}

	return visible, nil
}
