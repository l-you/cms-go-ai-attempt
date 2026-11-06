package content_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestTagIdentifierPreservesLegacyASCIIAndCase(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"Go_18", "go_18", "_", "42"} {
		id, err := content.NewTagIdentifier(raw)
		require.NoError(t, err)
		assert.Equal(t, raw, id.String())
	}

	for _, raw := range []string{"", " go", "go-lang", "Go!", "тег", "go\n", "go\x00"} {
		_, err := content.NewTagIdentifier(raw)
		require.Error(t, err)
	}
}

func TestTagTranslationValidatesExactLocaleAndRequiredText(t *testing.T) {
	t.Parallel()

	const title = "  Позначка 🚀  "

	value, err := content.NewTagTranslation(locale.Ukrainian, title)
	require.NoError(t, err)
	assert.Equal(t, title, value.Title())
	assert.Equal(t, locale.Ukrainian, value.Locale())

	for _, invalid := range []string{"", " \t\n\u00a0", "null\x00", "\xff"} {
		_, err := content.NewTagTranslation(locale.Ukrainian, invalid)
		require.Error(t, err)
	}

	_, err = content.NewTagTranslation(locale.Code("uk"), title)
	require.Error(t, err)
}
