package admin

import (
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const (
	schemaID      = "cms"
	activeState   = "active"
	inactiveState = "inactive"
)

type identityTraits struct {
	Email string `json:"email"`
}

type identityRequest struct {
	SchemaID   string         `json:"schema_id"`
	ExternalID string         `json:"external_id"`
	State      string         `json:"state"`
	Traits     identityTraits `json:"traits"`
}

type identityReply struct {
	ID         string          `json:"id"`
	SchemaID   string          `json:"schema_id"`
	ExternalID string          `json:"external_id"`
	State      string          `json:"state"`
	Traits     *identityTraits `json:"traits"`
}

func (reply identityReply) provisioned(commandID identifier.ID, email identity.Email) (identifier.ID, error) {
	if reply.SchemaID != schemaID || reply.State != activeState ||
		reply.ExternalID != commandID.String() || reply.Traits == nil || reply.Traits.Email != email.String() {
		return identifier.ID{}, errProvider
	}

	identityID, err := identifier.Parse(reply.ID)
	if err != nil {
		return identifier.ID{}, errProvider
	}

	return identityID, nil
}

func (reply identityReply) deactivated(expected identifier.ID) bool {
	return reply.ID == expected.String() && reply.SchemaID == schemaID && reply.State == inactiveState
}

func (reply identityReply) target(expected identifier.ID) bool {
	return reply.ID == expected.String() && reply.SchemaID == schemaID &&
		(reply.State == activeState || reply.State == inactiveState)
}
