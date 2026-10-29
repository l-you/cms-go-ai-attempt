package identity_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestRoleStableStorageValues(t *testing.T) {
	t.Parallel()

	assert.EqualValues(t, 1, identity.Owner)
	assert.EqualValues(t, 2, identity.Editor)
	assert.EqualValues(t, 13, identity.ReadSelf)

	for _, value := range []int16{1, 2} {
		role, err := identity.ParseRole(value)
		require.NoError(t, err)
		assert.True(t, role.Valid())
	}

	for _, value := range []int16{-1, 0, 3, 32767} {
		role, err := identity.ParseRole(value)
		require.Error(t, err)
		assert.False(t, role.Valid())
	}
}

func TestCapabilitiesMatrix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		capability identity.Capability
		editor     bool
		public     bool
	}{
		{capability: identity.ReadPublished, editor: true, public: true},
		{capability: identity.ReadDrafts, editor: true, public: false},
		{capability: identity.EditContent, editor: true, public: false},
		{capability: identity.ManageMedia, editor: true, public: false},
		{capability: identity.ManageContentJobs, editor: true, public: false},
		{capability: identity.RetrySafeJobs, editor: true, public: false},
		{capability: identity.ResolveUnknown, editor: false, public: false},
		{capability: identity.RebuildSearch, editor: true, public: false},
		{capability: identity.ReadRecords, editor: true, public: false},
		{capability: identity.ManageUsers, editor: false, public: false},
		{capability: identity.ManageSystem, editor: false, public: false},
		{capability: identity.RunMigration, editor: false, public: false},
		{capability: identity.ReadSelf, editor: true, public: false},
	}
	for _, item := range cases {
		assert.True(t, identity.Owner.Allows(item.capability))
		assert.Equal(t, item.editor, identity.Editor.Allows(item.capability))
		assert.Equal(t, item.public, item.capability.Public())
		assert.False(t, identity.Role(0).Allows(item.capability))
		assert.False(t, identity.Role(32767).Allows(item.capability))
	}

	for _, capability := range []identity.Capability{0, 14, 255} {
		assert.False(t, identity.Owner.Allows(capability))
		assert.False(t, identity.Editor.Allows(capability))
		assert.False(t, capability.Public())
	}
}
