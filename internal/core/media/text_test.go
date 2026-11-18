package media_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestLocalizedMediaTextPreservesExactContentAndNullability(t *testing.T) {
	t.Parallel()

	alt := "  Кіт \u65e5\u672c\u8a9e  "
	description := "рядок 1\nрядок 2"
	caption := ""
	text, err := media.NewLocalizedText(alt, &description, &caption)
	require.NoError(t, err)

	description = "changed"
	caption = "changed"

	actualDescription, hasDescription := text.Description()
	actualCaption, hasCaption := text.Caption()
	require.Equal(t, alt, text.Alt())
	require.Equal(t, "рядок 1\nрядок 2", actualDescription)
	require.True(t, hasDescription)
	require.Empty(t, actualCaption)
	require.True(t, hasCaption)

	plain, err := media.NewLocalizedText(alt, nil, nil)
	require.NoError(t, err)

	_, hasDescription = plain.Description()
	_, hasCaption = plain.Caption()

	require.False(t, hasDescription)
	require.False(t, hasCaption)
}

func TestLocalizedMediaTextEnforcesUTF8ByteLimitsAndRequiredAlt(t *testing.T) {
	t.Parallel()

	exact := strings.Repeat("я", media.MaxAltBytes/2)
	_, err := media.NewLocalizedText(exact, nil, nil)
	require.NoError(t, err)

	for _, alt := range []string{" \t\u00a0", exact + "я", "\x00", "\xff"} {
		_, err = media.NewLocalizedText(alt, nil, nil)
		require.ErrorIs(t, err, media.ErrMediaAlt)
	}

	description := strings.Repeat("d", media.MaxDescriptionBytes+1)
	_, err = media.NewLocalizedText(exact, &description, nil)
	require.ErrorIs(t, err, media.ErrMediaDescription)

	caption := strings.Repeat("c", media.MaxCaptionBytes+1)
	_, err = media.NewLocalizedText(exact, nil, &caption)
	require.ErrorIs(t, err, media.ErrMediaCaption)
}
