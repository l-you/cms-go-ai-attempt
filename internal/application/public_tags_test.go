package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

var errPublicTagRead = errors.New("synthetic public tag read failure")

type publicTagLookupFixture struct {
	name  string
	code  locale.Code
	calls int
	err   error
}

func (fixture *publicTagLookupFixture) FindPublicTag(
	_ context.Context, name content.TagIdentifier, code locale.Code,
) (application.PublicTag, bool, error) {
	fixture.name, fixture.code = name.String(), code
	fixture.calls++

	var absent application.PublicTag

	return absent, false, fixture.err
}

func TestPublicTagsPreservesCaseAndRejectsInvalidSelectorsBeforeStorage(t *testing.T) {
	t.Parallel()

	var fixture publicTagLookupFixture

	service := application.NewPublicTags(&fixture)
	_, found, err := service.ByIdentifier(t.Context(), "Go_18", locale.Ukrainian)
	require.NoError(t, err)
	assert.False(t, found)
	assert.Equal(t, "Go_18", fixture.name)
	assert.Equal(t, locale.Ukrainian, fixture.code)
	assert.Equal(t, 1, fixture.calls)

	for _, invalid := range []string{"", "go-lang", " tag", "тег"} {
		_, _, err = service.ByIdentifier(t.Context(), invalid, locale.Ukrainian)
		require.ErrorIs(t, err, application.ErrInvalidPublicTagSelector)
	}

	_, _, err = service.ByIdentifier(t.Context(), "Go_18", locale.Code("uk"))
	require.ErrorIs(t, err, application.ErrInvalidPublicTagSelector)
	assert.Equal(t, 1, fixture.calls)
}

func TestPublicTagsPreservesStorageFailure(t *testing.T) {
	t.Parallel()

	fixture := publicTagLookupFixture{name: "", code: "", calls: 0, err: errPublicTagRead}
	service := application.NewPublicTags(&fixture)
	_, found, err := service.ByIdentifier(t.Context(), "Go_18", locale.English)
	require.ErrorIs(t, err, errPublicTagRead)
	assert.False(t, found)
}
