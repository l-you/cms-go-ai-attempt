package application_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/idnahost"
	"github.com/RevoTale/cms-go/internal/application"
)

const iriTestPunycode = "https://xn--bcher-kva.example/"

func TestExternalLinkIRINormalizationUnifiesUnicodeAndASCIIHosts(t *testing.T) {
	t.Parallel()

	tests := []struct{ input, want string }{
		{"https://BÜCHER.example", iriTestPunycode},
		{"https://bu\u0308cher.example/", iriTestPunycode},
		{iriTestPunycode, iriTestPunycode},
		{"https://faß.de/", "https://xn--fa-hia.de/"},
		{"https://fass.de/", "https://fass.de/"},
		{"https://example.com./", "https://example.com./"},
		{"https://bücher.example。/", "https://xn--bcher-kva.example./"},
		{"https://ＦＯＯ。ＥＸＡＭＰＬＥ/", "https://foo.example/"},
		{"https://BÜCHER.example:8443/a?b=2&a=1#Part", "https://xn--bcher-kva.example:8443/a?b=2&a=1#Part"},
		{"https://bücher.example/#", "https://xn--bcher-kva.example/#"},
		{"https://bücher.example/?", "https://xn--bcher-kva.example/?"},
		{"https://bücher.example:00443/%7e", "https://xn--bcher-kva.example/~"},
		{"https://[2001:0DB8::1]:443/a", "https://[2001:db8::1]/a"},
		{"https://127.0.0.1:8443/", "https://127.0.0.1:8443/"},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			target, err := application.NormalizeExternalLinkTarget(test.input, idnahost.ASCII)
			require.NoError(t, err)
			assert.Equal(t, test.want, target.String())

			repeated, err := application.NormalizeExternalLinkTarget(target.String(), idnahost.ASCII)
			require.NoError(t, err)
			assert.Equal(t, target, repeated)
		})
	}
}

func TestExternalLinkIRINormalizationRejectsInvalidInputWithoutEcho(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{
		"", "http://bücher.example/", "https:bücher.example/a", "//bücher.example/",
		"https://user:secret@bücher.example/a", "https://bücher.example/ ",
		"https://bücher.example/a\\b", "https://bücher.example/\xff",
		"https://bücher.example/?x=%zz", "https://bücher.example:65536/",
		"https://xn--/", "https://xn--a.example/", "https://a\u200db.example/",
		"https://אa.example/", "https://。example.com/", "https://foo_bar.example/",
		"https://[fe80::1%25eth0]/",
		"https://" + strings.Repeat("a", 64) + ".example/",
		"https://" + strings.Repeat("a.", 127) + "a/", "https://bücher..example/",
	} {
		t.Run(raw, func(t *testing.T) {
			t.Parallel()

			target, err := application.NormalizeExternalLinkTarget(raw, idnahost.ASCII)
			assert.Empty(t, target.String())
			require.ErrorIs(t, err, application.ErrInvalidExternalLinkTarget)
			assert.EqualError(t, err, "invalid external link target")
		})
	}
}

func TestExternalLinkIRINormalizationRequiresConfiguredMapper(t *testing.T) {
	t.Parallel()

	target, err := application.NormalizeExternalLinkTarget("https://example.com/", nil)
	assert.Empty(t, target.String())
	require.ErrorIs(t, err, application.ErrInvalidExternalLinkTarget)
}
