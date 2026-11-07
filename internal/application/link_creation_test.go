package application_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestExternalLinkCreationRequiresFreshEditorialAuthority(t *testing.T) {
	t.Parallel()

	for _, role := range []identity.Role{identity.Owner, identity.Editor} {
		t.Run(fmt.Sprint(role), func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, role, true)
			port, command := externalLinkCreationFixture(t, auth)
			service, err := application.NewExternalLinkCreationService(port)
			require.NoError(t, err)
			receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), command)
			require.NoError(t, err)
			assert.Equal(t, port.receipt, receipt)
			assert.Equal(t, auth.user.ID(), port.lockedActor)
			assert.Equal(t, auth.user.ID(), port.readActor)
			assert.Equal(t, command.CommandID(), port.commandID)
			assert.Equal(t, command, port.accepted)
			assert.Equal(t, port.hash, port.acceptedHash)
			assert.Equal(t, trustedAuthRequestID, port.audit.RequestID)
			assert.Equal(t, 1, port.writes)
		})
	}
}

func TestExternalLinkCreationReplaysOnlyIdenticalContent(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()

	auth := newAuthFixture(t, identity.Editor, true)
	port, command := externalLinkCreationFixture(t, auth)
	port.replay = true
	service, err := application.NewExternalLinkCreationService(port)
	require.NoError(t, err)
	scope := fixtureScope(ctx, t, auth)
	receipt, err := service.Create(ctx, scope, command)
	require.NoError(t, err)
	assert.Equal(t, port.receipt, receipt)
	assert.Zero(t, port.writes)

	port.hash[0] ^= 1
	receipt, err = service.Create(ctx, scope, command)
	require.ErrorIs(t, err, application.ErrCommandConflict)
	assert.Zero(t, receipt)
	assert.Zero(t, port.writes)
}

func TestExternalLinkCreationChecksAuthorityBeforeReplay(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"link anonymous caller", "link actor disabled", "link actor absent", "wrong actor"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()

			auth := newAuthFixture(t, identity.Editor, true)
			port, command := externalLinkCreationFixture(t, auth)
			port.replay = true
			expected := application.ErrForbidden

			switch scenario {
			case "link anonymous caller":
				auth.sessionError = application.ErrUnauthenticated
				expected = application.ErrUnauthenticated
			case "link actor absent":
				port.found = false
			default:
				id := auth.user.ID()
				if scenario == "wrong actor" {
					id = command.CommandID()
				}

				actor, err := identity.NewUser(id, auth.user.IdentityID(), auth.user.Email(),
					identity.Editor, scenario != "link actor disabled")
				require.NoError(t, err)

				port.actor = actor
			}

			service, err := application.NewExternalLinkCreationService(port)
			require.NoError(t, err)
			receipt, err := service.Create(ctx, fixtureScope(ctx, t, auth), command)
			require.ErrorIs(t, err, expected)
			assert.Zero(t, receipt)
			assert.Zero(t, port.reads)
			assert.Zero(t, port.writes)
		})
	}
}
