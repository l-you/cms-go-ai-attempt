package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const publicAuthorTestSlug = "ada-example"

var errPublicAuthorRead = errors.New("synthetic public author read failure")

type publicAuthorLookupFixture struct {
	slug  string
	code  locale.Code
	calls int
	err   error
}

func (fixture *publicAuthorLookupFixture) FindPublicAuthor(
	_ context.Context, slug string, code locale.Code,
) (application.PublicAuthor, bool, error) {
	fixture.slug, fixture.code = slug, code
	fixture.calls++

	var absent application.PublicAuthor

	return absent, false, fixture.err
}

func TestPublicAuthorsNormalizesSelectorAndPreservesAbsence(t *testing.T) {
	t.Parallel()

	var fixture publicAuthorLookupFixture

	service := application.NewPublicAuthors(&fixture)
	_, found, err := service.BySlug(t.Context(), "Ada Example!", locale.Ukrainian)
	require.NoError(t, err)
	assert.False(t, found)
	assert.Equal(t, publicAuthorTestSlug, fixture.slug)
	assert.Equal(t, locale.Ukrainian, fixture.code)
	assert.Equal(t, 1, fixture.calls)

	_, _, err = service.BySlug(t.Context(), "!", locale.Ukrainian)
	require.ErrorIs(t, err, application.ErrInvalidPublicAuthorSelector)
	_, _, err = service.BySlug(t.Context(), publicAuthorTestSlug, locale.Code("uk"))
	require.ErrorIs(t, err, application.ErrInvalidPublicAuthorSelector)
	assert.Equal(t, 1, fixture.calls)
}

func TestPublicAuthorsPreservesStorageFailure(t *testing.T) {
	t.Parallel()

	fixture := publicAuthorLookupFixture{slug: "", code: "", calls: 0, err: errPublicAuthorRead}
	service := application.NewPublicAuthors(&fixture)
	_, found, err := service.BySlug(t.Context(), publicAuthorTestSlug, locale.Ukrainian)
	require.ErrorIs(t, err, errPublicAuthorRead)
	assert.False(t, found)
}
