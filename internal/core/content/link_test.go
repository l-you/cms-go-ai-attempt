package content_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/locale"
)

const (
	linkTestRoot          = "https://example.com/"
	linkTestPath          = "https://example.com/a"
	linkTestEmptyQuery    = "https://example.com/?"
	linkTestEmptyFragment = "https://example.com/#"
)

func TestExternalLinkTargetNormalizesWithoutChangingQueryOrFragment(t *testing.T) {
	t.Parallel()

	tests := []struct{ input, want string }{
		{"HTTPS://Example.COM:443", linkTestRoot},
		{"https://Example.COM:/", linkTestRoot},
		{"https://example.com:00443/a", linkTestPath},
		{"https://example.com:08443/a", "https://example.com:8443/a"},
		{"https://example.com/a/./b/../c/", "https://example.com/a/c/"},
		{"https://example.com/a//b", "https://example.com/a//b"},
		{"https://example.com/%7e/%2f/%2e%2E/x", "https://example.com/~/x"},
		{"https://example.com/a%2fb?b=2&a=1&a=3#Part", "https://example.com/a%2Fb?b=2&a=1&a=3#Part"},
		{"https://example.com/?q=%7e%2f+%20#%7e%2f", "https://example.com/?q=~%2F+%20#~%2F"},
		{linkTestEmptyQuery, linkTestEmptyQuery},
		{linkTestEmptyFragment, linkTestEmptyFragment},
		{"https://example.com/Назва?q=Назва#Розділ",
			"https://example.com/%D0%9D%D0%B0%D0%B7%D0%B2%D0%B0?q=%D0%9D%D0%B0%D0%B7%D0%B2%D0%B0" +
				"#%D0%A0%D0%BE%D0%B7%D0%B4%D1%96%D0%BB"},
		{"https://XN--BCHER-KVA.example/", "https://xn--bcher-kva.example/"},
		{"https://[2001:0DB8:0:0::1]:443/a", "https://[2001:db8::1]/a"},
		{"https://127.0.0.1:8443/", "https://127.0.0.1:8443/"},
		{"https://example.com./", "https://example.com./"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			target, err := content.NewExternalLinkTarget(test.input)
			require.NoError(t, err)
			assert.Equal(t, test.want, target.String())

			repeated, err := content.NewExternalLinkTarget(target.String())
			require.NoError(t, err)
			assert.Equal(t, target, repeated)
		})
	}
}

func TestExternalLinkTargetRejectsUnsafeOrNonURIInput(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"", "/relative", "//example.com/a", "http://example.com", "javascript:alert(1)",
		"https:example.com", "https:///example.com", "https://", "https://:443",
		"https://user@example.com", "https://user:secret@example.com",
		" https://example.com", "https://example.com/ ", "https://example.com/\n",
		"https://example.com/\x00", "https://example.com/\xff", "https://example.com/\\evil",
		"https://example.com/%zz", "https://example.com/?x=%zz", "https://example.com/#%zz",
		"https://example.com:0", "https://example.com:65536", "https://example.com:-1",
		"https://example.com:abc", "https://example.com/?x=%+1",
		"https://[example.com]/", "https://[127.0.0.1]/", "https://[fe80::1%25eth0]/",
		"https://exa_mple.com/", "https://-example.com/", "https://example..com/",
		"https://bücher.example/", "https://%65xample.com/",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()

			_, err := content.NewExternalLinkTarget(raw)
			require.Error(t, err)
			assert.EqualError(t, err, "invalid external link target")
		})
	}
}

func TestExternalLinkTranslationRequiresExactLocaleAndTitle(t *testing.T) {
	t.Parallel()

	const title = "  Зовнішнє посилання 🚀  "

	text, err := content.NewExternalLinkTranslation(locale.Ukrainian, title)
	require.NoError(t, err)
	assert.Equal(t, title, text.Title())
	assert.Equal(t, locale.Ukrainian, text.Locale())

	for _, title := range []string{"", " \t\n\u00a0", "null\x00", "\xff"} {
		_, err := content.NewExternalLinkTranslation(locale.English, title)
		require.Error(t, err)
	}

	_, err = content.NewExternalLinkTranslation(locale.Code("uk"), title)
	require.Error(t, err)
}
