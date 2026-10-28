package application_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
)

func TestCredentialOpaqueAndBounded(t *testing.T) {
	t.Parallel()

	const value = "opaque-credential_ABC123+/="

	cookie, err := application.NewCookieCredential(value)
	require.NoError(t, err)
	bearer, err := application.NewBearerCredential(value)
	require.NoError(t, err)
	assert.True(t, cookie.Valid())
	assert.True(t, bearer.Valid())
	assert.Equal(t, application.CredentialCookie, cookie.Kind())
	assert.Equal(t, application.CredentialBearer, bearer.Kind())
	assert.Equal(t, value, cookie.Value())
	assert.Equal(t, value, bearer.Value())

	for _, credential := range []application.Credential{cookie, bearer} {
		formatted := fmt.Sprintf("%s %v %+v %#v", credential, credential, credential, credential)
		exposed := strings.Contains(formatted, value)
		assert.False(t, exposed, "credential formatting must never expose its value")
	}

	_, err = application.NewCookieCredential(strings.Repeat("a", 4096))
	require.NoError(t, err)
	_, err = application.NewBearerCredential(strings.Repeat("a", 4096))
	require.NoError(t, err)

	var zero application.Credential

	assert.False(t, zero.Valid())
	assert.Empty(t, zero.Value())
}

func TestCredentialRejectsHeaderInjection(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"", "a b", "a\tb", "a\rb", "a\nb", "a;b", "a,b", `"quoted"`, `a\b`,
		"a\x7fb", "a\u00e9b", strings.Repeat("a", 4097),
	} {
		_, err := application.NewCookieCredential(value)
		require.ErrorIs(t, err, application.ErrInvalidCredential)
		_, err = application.NewBearerCredential(value)
		require.ErrorIs(t, err, application.ErrInvalidCredential)
	}

	for _, value := range []string{"a!b", "a%b", "a:b"} {
		_, err := application.NewCookieCredential(value)
		require.NoError(t, err)
		_, err = application.NewBearerCredential(value)
		require.ErrorIs(t, err, application.ErrInvalidCredential)
	}
}
