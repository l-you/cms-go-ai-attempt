package locale_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestLocaleCodes(t *testing.T) {
	t.Parallel()

	for _, text := range []string{"en-US", "uk-UA", "de-DE", "hi-IN", "ja-JP", "ru-RU", "fr-FR", "es-ES"} {
		code, err := locale.Parse(text)
		require.NoError(t, err)
		assert.Equal(t, text, string(code))
	}

	for _, text := range []string{"", "en", "en-us", "uk", "en-GB", "../en-US", " en-US"} {
		_, err := locale.Parse(text)
		require.Error(t, err)
		assert.EqualError(t, err, "unsupported locale code")
	}
}
