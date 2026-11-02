package identity

import (
	"crypto/sha256"
	"errors"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

var errProvisionRequest = errors.New("invalid identity provision request")

// ProvisionRequest is a normalized owner command body, separate from the private accepted job.
type ProvisionRequest struct {
	commandID identifier.ID
	email     Email
	role      Role
}

// NewProvisionRequest accepts a valid client command UUID, canonical mailbox and closed role.
func NewProvisionRequest(commandID identifier.ID, email string, role Role) (ProvisionRequest, error) {
	mailbox, err := ParseEmail(email)
	if err != nil || !commandID.Valid() || !role.Valid() {
		return ProvisionRequest{}, errProvisionRequest
	}

	return ProvisionRequest{commandID: commandID, email: mailbox, role: role}, nil
}

// CommandID belongs to the actor/operation-scoped idempotency key.
func (request ProvisionRequest) CommandID() identifier.ID { return request.commandID }

// Email is normalized once before request comparison or durable acceptance.
func (request ProvisionRequest) Email() Email { return request.email }

// Role is explicit local CMS authority; it is never an Ory trait.
func (request ProvisionRequest) Role() Role { return request.role }

// Fingerprint hashes the versioned normalized body, excluding the separate scoped key.
func (request ProvisionRequest) Fingerprint() ([sha256.Size]byte, error) {
	role := request.role
	if !request.commandID.Valid() || !request.email.Valid() || role < Owner || role > Editor {
		return [sha256.Size]byte{}, errProvisionRequest
	}

	body := []byte("cms.identity.provision/v1\x00")
	body = append(body, byte(role))
	body = append(body, request.email.String()...)

	return sha256.Sum256(body), nil
}

// String excludes mailbox and command body from diagnostics.
func (ProvisionRequest) String() string { return "identity provision request [redacted]" }

// GoString also redacts Go-syntax formatting.
func (request ProvisionRequest) GoString() string { return request.String() }
