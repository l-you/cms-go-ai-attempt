package media_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/core/media"
)

func TestTranslationCommandsPreserveExactScopeAndHead(t *testing.T) {
	t.Parallel()

	commandID := mediaCommandFixtureID(t, "019bed23-1c20-7000-8000-000000000011")
	medium := mediaCommandFixtureID(t, "019bed23-1c20-7000-8000-000000000012")
	head := mediaCommandFixtureID(t, "019bed23-1c20-7000-8000-000000000013")
	source := mediaCommandFixtureID(t, "019bed23-1c20-7000-8000-000000000014")
	caption := ""
	text, err := media.NewLocalizedText(" Вид з вікна ", nil, &caption)
	require.NoError(t, err)

	add, err := media.NewAddTranslation(commandID, medium, locale.Ukrainian, text)
	require.NoError(t, err)
	require.True(t, add.Valid())
	require.Equal(t, commandID, add.ID())
	require.Equal(t, medium, add.MediaID())
	require.Equal(t, locale.Ukrainian, add.Locale())
	require.Equal(t, media.TranslationAdd, add.Action())
	require.Zero(t, add.ExpectedVersion())
	require.Zero(t, add.ExpectedRevisionID())

	edit, err := media.NewEditTranslation(commandID, medium, locale.Ukrainian, 3, head, text)
	require.NoError(t, err)
	require.Equal(t, text, edit.Text())
	require.Equal(t, media.TranslationEdit, edit.Action())
	require.EqualValues(t, 3, edit.ExpectedVersion())
	require.Equal(t, head, edit.ExpectedRevisionID())

	restore, err := media.NewRestoreTranslation(commandID, medium, locale.Ukrainian, 3, head, source)
	require.NoError(t, err)
	require.Equal(t, media.TranslationRestore, restore.Action())
	require.Equal(t, source, restore.SourceRevisionID())
	require.Zero(t, restore.Text())
}

func TestTranslationCommandsRejectInvalidScopeOrHead(t *testing.T) {
	t.Parallel()

	commandID := mediaCommandFixtureID(t, "019bed23-1c20-7000-8000-000000000015")
	text, err := media.NewLocalizedText("Медіа", nil, nil)
	require.NoError(t, err)

	var emptyID identifier.ID

	var emptyText media.LocalizedText

	_, err = media.NewAddTranslation(commandID, commandID, locale.Code("uk"), text)
	require.ErrorIs(t, err, media.ErrInvalidTranslationCommand)
	_, err = media.NewAddTranslation(emptyID, commandID, locale.Ukrainian, text)
	require.ErrorIs(t, err, media.ErrInvalidTranslationCommand)
	_, err = media.NewAddTranslation(commandID, commandID, locale.Ukrainian, emptyText)
	require.ErrorIs(t, err, media.ErrInvalidTranslationCommand)
	_, err = media.NewEditTranslation(commandID, commandID, locale.Ukrainian, 0, commandID, text)
	require.ErrorIs(t, err, media.ErrInvalidTranslationCommand)
	_, err = media.NewEditTranslation(commandID, commandID, locale.Ukrainian, 1, emptyID, text)
	require.ErrorIs(t, err, media.ErrInvalidTranslationCommand)
	_, err = media.NewRestoreTranslation(commandID, commandID, locale.Ukrainian, 1, commandID, emptyID)
	require.ErrorIs(t, err, media.ErrInvalidTranslationCommand)
}

func mediaCommandFixtureID(t *testing.T, value string) identifier.ID {
	t.Helper()

	id, err := identifier.Parse(value)
	require.NoError(t, err)

	return id
}
