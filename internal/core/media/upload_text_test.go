package media_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestUploadFingerprintBindsInitialTextAndLocale(t *testing.T) {
	t.Parallel()

	upload, err := media.NewUploadMetadata("sample.png", "image/png", 7, nil)
	require.NoError(t, err)

	caption := ""
	text, err := media.NewLocalizedText("Кіт", nil, &caption)
	require.NoError(t, err)
	noCaption, err := media.NewLocalizedText("Кіт", nil, nil)
	require.NoError(t, err)

	ukrainian, err := upload.WithInitialText(locale.Ukrainian, text)
	require.NoError(t, err)
	english, err := upload.WithInitialText(locale.English, text)
	require.NoError(t, err)
	absent, err := upload.WithInitialText(locale.Ukrainian, noCaption)
	require.NoError(t, err)

	require.NotEqual(t, upload.Fingerprint(), ukrainian.Fingerprint())
	require.NotEqual(t, english.Fingerprint(), ukrainian.Fingerprint())
	require.NotEqual(t, absent.Fingerprint(), ukrainian.Fingerprint())
	code, attached := ukrainian.InitialText()
	require.Equal(t, locale.Ukrainian, code)
	require.Equal(t, text, attached)
}
