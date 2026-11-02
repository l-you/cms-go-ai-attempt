package jobs

import (
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

var errIdentityCommand = errors.New("invalid identity job command")

// ProvisionIdentityInput contains only immutable normalized traits, never credentials.
type ProvisionIdentityInput struct {
	CommandID identifier.ID
	Email     identity.Email
	Role      identity.Role
}

// IdentityCommand is a closed, copied provision/deactivate variant.
type IdentityCommand struct {
	kind       Kind
	provision  ProvisionIdentityInput
	identityID identifier.ID
}

// NewProvisionIdentityCommand validates the exact provision variant.
func NewProvisionIdentityCommand(input ProvisionIdentityInput) (IdentityCommand, error) {
	if !input.CommandID.Valid() || !input.Email.Valid() || !input.Role.Valid() {
		return IdentityCommand{}, errIdentityCommand
	}

	return IdentityCommand{kind: ProvisionIdentity, provision: input, identityID: identifier.ID{}}, nil
}

// NewDeactivateIdentityCommand requires a valid externally owned UUID.
func NewDeactivateIdentityCommand(identityID identifier.ID) (IdentityCommand, error) {
	if !identityID.Valid() {
		return IdentityCommand{}, errIdentityCommand
	}

	return IdentityCommand{
		kind:       DeactivateIdentity,
		provision:  ProvisionIdentityInput{CommandID: identifier.ID{}, Email: identity.Email{}, Role: 0},
		identityID: identityID,
	}, nil
}

// Kind distinguishes the validated variant; zero remains invalid.
func (command IdentityCommand) Kind() Kind { return command.kind }

// Provision returns copied provision input only for that variant.
func (command IdentityCommand) Provision() (ProvisionIdentityInput, bool) {
	return command.provision, command.kind == ProvisionIdentity
}

// Deactivate returns the external identity only for that variant.
func (command IdentityCommand) Deactivate() (identifier.ID, bool) {
	return command.identityID, command.kind == DeactivateIdentity
}

// String prevents accidental diagnostic disclosure of identity traits.
func (IdentityCommand) String() string { return "identity command [redacted]" }

// GoString preserves redaction under Go-syntax formatting.
func (command IdentityCommand) GoString() string { return command.String() }

// String redacts traits even after the provision input is extracted from its variant.
func (ProvisionIdentityInput) String() string { return "identity provision input [redacted]" }

// GoString redacts the extracted input under Go-syntax formatting.
func (input ProvisionIdentityInput) GoString() string { return input.String() }
