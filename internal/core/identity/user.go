package identity

import (
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errUser = errors.New("invalid CMS identity binding")

// User is a validated local identity binding; credentials and sessions belong to Ory.
type User struct {
	id         identifier.ID
	identityID identifier.ID
	email      Email
	role       Role
	active     bool
}

// NewUser requires an owned v7 ID and a valid externally owned identity ID.
func NewUser(id, identityID identifier.ID, email Email, role Role, active bool) (User, error) {
	if !id.IsV7() || !identityID.Valid() || !email.Valid() || !role.Valid() {
		return User{}, errUser
	}

	return User{id: id, identityID: identityID, email: email, role: role, active: active}, nil
}

// ID is the CMS-owned v7 identifier.
func (user User) ID() identifier.ID { return user.id }

// IdentityID is the externally owned Ory identifier.
func (user User) IdentityID() identifier.ID { return user.identityID }

// Email is the canonical migration/display mailbox, never proof of a session.
func (user User) Email() Email { return user.email }

// Role is the validated local authority.
func (user User) Role() Role { return user.role }

// Active requires local enablement as well as the independently verified Ory session.
func (user User) Active() bool { return user.active }
