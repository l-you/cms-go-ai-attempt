package content_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
)

func FuzzExternalLinkTargetCanonicalRoundTrip(f *testing.F) {
	for _, seed := range []string{
		"https://Example.com:443/a/../b?q=%7e#Part",
		"https://[2001:db8::1]/", linkTestEmptyQuery, linkTestEmptyFragment,
		"https://example.com/Назва?q=Назва", "https://example.com/?x=%+1",
		"https://user:secret@example.com/", "",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		target, err := content.NewExternalLinkTarget(raw)
		if err != nil {
			return
		}

		parsed, err := url.Parse(target.String())
		require.NoError(t, err)
		assert.Equal(t, "https", parsed.Scheme)
		assert.NotEmpty(t, parsed.Host)
		assert.Nil(t, parsed.User)
		assert.Empty(t, parsed.Opaque)

		repeated, err := content.NewExternalLinkTarget(target.String())
		require.NoError(t, err)
		assert.Equal(t, target, repeated)
	})
}

func TestExternalLinkTargetPreservesMeaningfulDistinctions(t *testing.T) {
	t.Parallel()

	for _, pair := range [][2]string{
		{linkTestPath, "https://example.com/A"},
		{linkTestPath, "https://example.com/a/"},
		{"https://example.com/a/b", "https://example.com/a%2Fb"},
		{"https://example.com/?a=1&b=2", "https://example.com/?b=2&a=1"},
		{"https://example.com/?a=1", "https://example.com/?a=1&a=1"},
		{"https://example.com/?q=+", "https://example.com/?q=%20"},
		{linkTestRoot, linkTestEmptyQuery},
		{"https://example.com/#A", "https://example.com/#a"},
		{linkTestRoot, linkTestEmptyFragment},
	} {
		left, err := content.NewExternalLinkTarget(pair[0])
		require.NoError(t, err)
		right, err := content.NewExternalLinkTarget(pair[1])
		require.NoError(t, err)
		assert.NotEqual(t, left, right)
	}
}
