package content_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

func TestContentPostTranslationPreservesValidatedValues(t *testing.T) {
	t.Parallel()

	body := "  " + strings.Repeat("🙂", 253)
	title := strings.Repeat("ї", 100)
	post, err := content.NewPostTranslation(locale.Ukrainian, title, body)
	require.NoError(t, err)
	assert.Equal(t, locale.Ukrainian, post.Locale())
	assert.Equal(t, title, post.Title())
	assert.Equal(t, body, post.Markdown())
	assert.Equal(t, content.KindLong, post.Kind())

	short, err := content.NewPostTranslation(locale.Japanese, "", strings.Repeat("\u65e5", 254))
	require.NoError(t, err)
	assert.Equal(t, content.KindShort, short.Kind())
	assert.Empty(t, short.Title())

	_, err = content.NewPostTranslation(locale.Japanese, "", "\u65e5🙂")
	require.NoError(t, err)
	_, err = content.NewPostTranslation(locale.Japanese, title, strings.Repeat("🙂", 10000))
	require.NoError(t, err)
}

func TestContentPostTranslationRejectsInvalidFields(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("🙂", 255)
	cases := []struct {
		name  string
		code  locale.Code
		title string
		body  string
		want  error
	}{
		{name: "unknown locale", code: "en", title: "", body: "ab", want: content.ErrPostTranslationLocale},
		{name: "short body", code: locale.English, title: "", body: "🙂", want: content.ErrPostMarkdown},
		{name: "oversized body", code: locale.English, title: "Title",
			body: strings.Repeat("🙂", 10001), want: content.ErrPostMarkdown},
		{name: "invalid body encoding", code: locale.English, title: "", body: "a\xff", want: content.ErrPostMarkdown},
		{name: "body NUL", code: locale.English, title: "", body: "a\x00", want: content.ErrPostMarkdown},
		{name: "missing long title", code: locale.English, title: "", body: long, want: content.ErrPostTitle},
		{name: "blank long title", code: locale.English, title: "\u2003", body: long, want: content.ErrPostTitle},
		{name: "oversized short title", code: locale.English, title: strings.Repeat("🙂", 101),
			body: "ab", want: content.ErrPostTitle},
		{name: "title NUL", code: locale.English, title: "a\x00", body: "ab", want: content.ErrPostTitle},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			value, err := content.NewPostTranslation(test.code, test.title, test.body)
			require.ErrorIs(t, err, test.want)
			assert.Zero(t, value)
		})
	}
}
