package identity_test

import (
	"crypto/sha256"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestAuthorityChangeBindsTargetRoleAndOperation(t *testing.T) {
	t.Parallel()

	command, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	target, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	disable, err := identity.NewDisableUserRequest(command, target)
	require.NoError(t, err)
	role, err := identity.NewChangeUserRoleRequest(command, target, identity.Editor)
	require.NoError(t, err)
	same, err := identity.NewDisableUserRequest(target, target)
	require.NoError(t, err)

	disableHash, err := disable.Fingerprint()
	require.NoError(t, err)
	roleHash, err := role.Fingerprint()
	require.NoError(t, err)
	sameHash, err := same.Fingerprint()
	require.NoError(t, err)

	targetBytes := target.Bytes()

	assert.Equal(t, sha256.Sum256(append([]byte("cms.identity.disable/v1\x00"), targetBytes[:]...)), disableHash)
	assert.Equal(t, sha256.Sum256(append([]byte("cms.identity.role/v1\x00\x02"), targetBytes[:]...)), roleHash)
	assert.Equal(t, disableHash, sameHash)
	assert.Equal(t, identity.DisableUser, disable.Operation())
	assert.Equal(t, identity.ChangeUserRole, role.Operation())
	assert.Equal(t, target, role.TargetID())
	assert.Equal(t, command, role.CommandID())
	assert.Equal(t, identity.Editor, role.DesiredRole())
}

func TestAuthorityChangeRejectsInvalidIdentifiersAndRole(t *testing.T) {
	t.Parallel()

	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	target, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)

	var empty identifier.ID

	_, err = identity.NewDisableUserRequest(external, external)
	require.Error(t, err)
	_, err = identity.NewDisableUserRequest(empty, target)
	require.Error(t, err)
	_, err = identity.NewChangeUserRoleRequest(external, target, 0)
	require.Error(t, err)

	var request identity.AuthorityChange

	digest, err := request.Fingerprint()
	require.Error(t, err)
	assert.Zero(t, digest)
}
