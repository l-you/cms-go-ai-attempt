package identity_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestCanonicalEmail(t *testing.T) {
	t.Parallel()

	email, err := identity.ParseEmail("  Editor+CMS@Example.TEST  ")
	require.NoError(t, err)
	assert.Equal(t, "editor+cms@example.test", email.String())
	assert.True(t, email.Valid())

	for _, value := range []string{
		"", "invalid", "@example.test", "editor@", "a@@example.test", "a b@example.test",
		"Editor <editor@example.test>", "editor@example.test\r\nBcc:other@example.test",
		strings.Repeat("a", 255) + "@example.test", string([]byte{255}) + "@example.test",
	} {
		email, err = identity.ParseEmail(value)
		require.Error(t, err)
		assert.False(t, email.Valid())
	}
}

func TestStrictUserBinding(t *testing.T) {
	t.Parallel()

	userID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	externalID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)
	user, err := identity.NewUser(userID, externalID, email, identity.Editor, true)
	require.NoError(t, err)
	assert.Equal(t, userID, user.ID())
	assert.Equal(t, externalID, user.IdentityID())
	assert.Equal(t, email, user.Email())
	assert.Equal(t, identity.Editor, user.Role())
	assert.True(t, user.Active())

	disabled, err := identity.NewUser(userID, externalID, email, identity.Owner, false)
	require.NoError(t, err)
	assert.False(t, disabled.Active())

	var zeroID identifier.ID

	var zeroEmail identity.Email

	_, err = identity.NewUser(externalID, externalID, email, identity.Editor, true)
	require.Error(t, err)
	_, err = identity.NewUser(userID, zeroID, email, identity.Editor, true)
	require.Error(t, err)
	_, err = identity.NewUser(userID, externalID, zeroEmail, identity.Editor, true)
	require.Error(t, err)
	_, err = identity.NewUser(userID, externalID, email, identity.Role(0), true)
	require.Error(t, err)
}
