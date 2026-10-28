package application

import (
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

// AuditContext contains trusted request metadata supplied by the transport, never client input fields.
type AuditContext struct {
	RequestID string
}

// Principal carries only local CMS authority and safe request audit context.
type Principal struct {
	id    identifier.ID
	role  identity.Role
	audit AuditContext
}

// ID is the local CMS user identifier.
func (principal Principal) ID() identifier.ID { return principal.id }

// Role is the local CMS role, never an Ory trait.
func (principal Principal) Role() identity.Role { return principal.role }

// RequestID is the server-owned audit correlation value.
func (principal Principal) RequestID() string { return principal.audit.RequestID }
