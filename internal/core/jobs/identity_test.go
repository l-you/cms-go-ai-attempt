package jobs_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

func TestIdentityJobCommandsKeepTypedVariantsAndCopies(t *testing.T) {
	t.Parallel()

	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	input := jobs.ProvisionIdentityInput{CommandID: commandID, Email: email, Role: identity.Editor}
	command, err := jobs.NewProvisionIdentityCommand(input)
	require.NoError(t, err)
	assert.Equal(t, jobs.ProvisionIdentity, command.Kind())
	copied, present := command.Provision()
	require.True(t, present)
	assert.Equal(t, input, copied)
	copied.Role = identity.Owner
	unchanged, present := command.Provision()
	require.True(t, present)
	assert.Equal(t, identity.Editor, unchanged.Role)

	_, present = command.Deactivate()
	assert.False(t, present)

	deactivate, err := jobs.NewDeactivateIdentityCommand(commandID)
	require.NoError(t, err)
	assert.Equal(t, jobs.DeactivateIdentity, deactivate.Kind())
	target, present := deactivate.Deactivate()
	require.True(t, present)
	assert.Equal(t, commandID, target)

	_, present = deactivate.Provision()
	assert.False(t, present)

	for _, value := range []jobs.IdentityCommand{command, deactivate} {
		diagnostic := fmt.Sprintf("%v / %#v", value, value)
		assert.NotContains(t, diagnostic, email.String())
		assert.NotContains(t, diagnostic, commandID.String())
		assert.Contains(t, diagnostic, "redacted")
	}
}

func TestIdentityJobCommandsRejectInvalidAndEmptyValues(t *testing.T) {
	t.Parallel()

	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	input := jobs.ProvisionIdentityInput{CommandID: commandID, Email: email, Role: identity.Editor}

	for _, alter := range []func(*jobs.ProvisionIdentityInput){
		func(value *jobs.ProvisionIdentityInput) { value.CommandID = identifier.ID{} },
		func(value *jobs.ProvisionIdentityInput) { value.Email = identity.Email{} },
		func(value *jobs.ProvisionIdentityInput) { value.Role = 0 },
		func(value *jobs.ProvisionIdentityInput) { value.Role = 3 },
	} {
		invalid := input
		alter(&invalid)
		_, createErr := jobs.NewProvisionIdentityCommand(invalid)
		require.Error(t, createErr)
		assert.NotContains(t, createErr.Error(), email.String())
	}

	_, err = jobs.NewDeactivateIdentityCommand(identifier.ID{})
	require.Error(t, err)

	var zero jobs.IdentityCommand

	assert.Equal(t, jobs.Kind(0), zero.Kind())
	_, present := zero.Provision()
	assert.False(t, present)
	_, present = zero.Deactivate()
	assert.False(t, present)
}

func TestIdentityJobProvisionInputRedactsDiagnostics(t *testing.T) {
	t.Parallel()

	commandID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)

	input := jobs.ProvisionIdentityInput{CommandID: commandID, Email: email, Role: identity.Editor}
	command, err := jobs.NewProvisionIdentityCommand(input)
	require.NoError(t, err)

	extracted, present := command.Provision()
	require.True(t, present)

	diagnostic := fmt.Sprintf("%v / %#v", extracted, extracted)
	assert.NotContains(t, diagnostic, email.String())
	assert.NotContains(t, diagnostic, commandID.String())
	assert.Contains(t, diagnostic, "redacted")
}
