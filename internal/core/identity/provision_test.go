package identity_test

import (
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const provisionFixtureEmail = "editor@example.test"

func TestProvisionRequestNormalizesAndFingerprintsBody(t *testing.T) {
	t.Parallel()

	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	first, err := identity.NewProvisionRequest(commandID, "  Editor@Example.Test ", identity.Editor)
	require.NoError(t, err)
	second, err := identity.NewProvisionRequest(commandID, provisionFixtureEmail, identity.Editor)
	require.NoError(t, err)
	assert.Equal(t, commandID, first.CommandID())
	assert.Equal(t, identity.Editor, first.Role())
	assert.Equal(t, provisionFixtureEmail, first.Email().String())
	fingerprint, err := first.Fingerprint()
	require.NoError(t, err)
	other, err := second.Fingerprint()
	require.NoError(t, err)
	assert.Equal(t, fingerprint, other)
	assert.Equal(t, "edc10a02c809953a9f94c6dc73dc924fb0b2e4a7efef29a9429c51bc69fc80f4", hex.EncodeToString(fingerprint[:]))
	assert.NotContains(t, fmt.Sprintf("%v / %#v", first, first), provisionFixtureEmail)
}

func TestProvisionRequestRejectsInvalidValuesAndZeroFingerprint(t *testing.T) {
	t.Parallel()

	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)

	for _, test := range []struct {
		id    identifier.ID
		email string
		role  identity.Role
	}{
		{identifier.ID{}, provisionFixtureEmail, identity.Editor},
		{commandID, "not a mailbox", identity.Editor},
		{commandID, provisionFixtureEmail, identity.Role(0)},
		{commandID, provisionFixtureEmail, identity.Role(255)},
	} {
		_, err = identity.NewProvisionRequest(test.id, test.email, test.role)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), test.email)
	}

	var empty identity.ProvisionRequest

	digest, err := empty.Fingerprint()
	require.Error(t, err)
	assert.Zero(t, digest)
}

func TestProvisionRequestFingerprintExcludesScopedKeyAndDistinguishesBody(t *testing.T) {
	t.Parallel()

	firstID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	secondID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	first, err := identity.NewProvisionRequest(firstID, provisionFixtureEmail, identity.Editor)
	require.NoError(t, err)
	second, err := identity.NewProvisionRequest(secondID, provisionFixtureEmail, identity.Editor)
	require.NoError(t, err)
	owner, err := identity.NewProvisionRequest(firstID, provisionFixtureEmail, identity.Owner)
	require.NoError(t, err)
	otherEmail, err := identity.NewProvisionRequest(firstID, "another@example.test", identity.Editor)
	require.NoError(t, err)
	original, err := first.Fingerprint()
	require.NoError(t, err)
	sameBody, err := second.Fingerprint()
	require.NoError(t, err)
	differentRole, err := owner.Fingerprint()
	require.NoError(t, err)
	differentEmail, err := otherEmail.Fingerprint()
	require.NoError(t, err)
	assert.Equal(t, original, sameBody)
	assert.NotEqual(t, original, differentRole)
	assert.NotEqual(t, original, differentEmail)
}
