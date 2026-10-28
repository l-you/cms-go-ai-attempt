package application_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestPublicLocales(t *testing.T) {
	t.Parallel()

	store := localeStore{rows: []locale.Locale{
		{Code: locale.English, Enabled: true, IsDefault: true, DisplayName: "English"},
		{Code: locale.Ukrainian, Enabled: false, IsDefault: false, DisplayName: "Українська"},
		{Code: locale.German, Enabled: true, IsDefault: false, DisplayName: "Deutsch"},
	}, failure: nil}
	result, err := application.NewLocales(store).Public(t.Context())
	require.NoError(t, err)
	require.Len(t, result, 2)
	assert.Equal(t, locale.English, result[0].Code)
	assert.Equal(t, locale.German, result[1].Code)
}

func TestPublicLocalesCancellation(t *testing.T) {
	t.Parallel()

	store := localeStore{rows: nil, failure: context.Canceled}
	result, err := application.NewLocales(store).Public(t.Context())
	require.ErrorIs(t, err, context.Canceled)
	assert.Nil(t, result)
}

type localeStore struct {
	rows    []locale.Locale
	failure error
}

func (store localeStore) List(context.Context) ([]locale.Locale, error) {
	return store.rows, store.failure
}
