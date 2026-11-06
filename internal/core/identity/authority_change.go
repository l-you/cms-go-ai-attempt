package identity

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

// AuthorityOperation is the closed persisted command category for local authority changes.
type AuthorityOperation int16

const (
	// DisableUser disables a CMS mapping and queues private identity deactivation.
	DisableUser AuthorityOperation = 2
	// ChangeUserRole changes the CMS role of an active mapping.
	ChangeUserRole AuthorityOperation = 3
)

var errAuthorityChange = errors.New("invalid authority change request")

// AuthorityChange carries immutable, validated input for one user authority command.
type AuthorityChange struct {
	commandID identifier.ID
	targetID  identifier.ID
	operation AuthorityOperation
	role      Role
}

// NewDisableUserRequest accepts a client command UUID and a CMS-owned target UUIDv7.
func NewDisableUserRequest(command, target identifier.ID) (AuthorityChange, error) {
	return newAuthorityChange(command, target, DisableUser, 0)
}

// NewChangeUserRoleRequest accepts a client key, CMS target and desired local role.
func NewChangeUserRoleRequest(command, target identifier.ID, role Role) (AuthorityChange, error) {
	return newAuthorityChange(command, target, ChangeUserRole, role)
}

func newAuthorityChange(
	command, target identifier.ID, operation AuthorityOperation, role Role,
) (AuthorityChange, error) {
	request := AuthorityChange{commandID: command, targetID: target, operation: operation, role: role}
	if !request.valid() {
		return AuthorityChange{}, errAuthorityChange
	}

	return request, nil
}

// CommandID is scoped by the authenticated actor and operation.
func (request AuthorityChange) CommandID() identifier.ID { return request.commandID }

// TargetID identifies the local mapping, independently of the Ory identity.
func (request AuthorityChange) TargetID() identifier.ID { return request.targetID }

// Operation identifies the command's durable acceptance namespace.
func (request AuthorityChange) Operation() AuthorityOperation { return request.operation }

// DesiredRole returns a local role for ChangeUserRole and zero for DisableUser.
func (request AuthorityChange) DesiredRole() Role { return request.role }

// Fingerprint binds the operation and body while excluding the separately scoped key.
func (request AuthorityChange) Fingerprint() ([sha256.Size]byte, error) {
	if !request.valid() {
		return [sha256.Size]byte{}, errAuthorityChange
	}

	target := request.targetID.Bytes()

	switch request.operation {
	case DisableUser:
		return sha256.Sum256(append([]byte("cms.identity.disable/v1\x00"), target[:]...)), nil
	case ChangeUserRole:
		body := []byte("cms.identity.role/v1\x00\x01")
		if request.role == Editor {
			body[len(body)-1] = 2
		}

		return sha256.Sum256(append(body, target[:]...)), nil
	default:
		return [sha256.Size]byte{}, errAuthorityChange
	}
}

// String excludes user identifiers and request data from diagnostics.
func (AuthorityChange) String() string { return "authority change [redacted]" }

// GoString also redacts diagnostic formatting.
func (request AuthorityChange) GoString() string { return request.String() }

func (request AuthorityChange) valid() bool {
	if !request.commandID.Valid() || !request.targetID.IsV7() {
		return false
	}

	switch request.operation {
	case DisableUser:
		return request.role == 0
	case ChangeUserRole:
		return request.role.Valid()
	default:
		return false
	}
}
