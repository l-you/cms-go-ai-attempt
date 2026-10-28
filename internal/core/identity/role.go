// Package identity defines CMS authority independently of credentials and sessions.
package identity

import "errors"

// Role is the stable PostgreSQL smallint mapping; zero never represents an authenticated role.
type Role int16

const (
	// Owner controls identity and system operations in addition to editorial capabilities.
	Owner Role = 1
	// Editor preserves authenticated legacy editorial capabilities.
	Editor Role = 2
)

var errRole = errors.New("unknown CMS role")

// ParseRole rejects unknown persisted values instead of granting fallback authority.
func ParseRole(value int16) (Role, error) {
	role := Role(value)
	if !role.Valid() {
		return 0, errRole
	}

	return role, nil
}

// Valid reports whether the value is one of the approved storage roles.
func (role Role) Valid() bool {
	return role == Owner || role == Editor
}
