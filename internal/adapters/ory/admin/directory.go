package admin

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const identitiesPath = "/admin/identities"

// Find resolves one stable external command, never credentials or CMS authority.
func (directory *Directory) Find(
	ctx context.Context, commandID identifier.ID, email identity.Email,
) (identifier.ID, bool, error) {
	if !commandID.Valid() || !email.Valid() {
		return identifier.ID{}, false, errInput
	}

	reply, status, err := directory.exchange(ctx, http.MethodGet,
		identitiesPath+"/by/external/"+commandID.String(), "", nil)
	if err != nil {
		return identifier.ID{}, false, err
	}

	if status == http.StatusNotFound {
		return identifier.ID{}, false, nil
	}

	if status != http.StatusOK {
		return identifier.ID{}, false, unavailable(ctx, errProvider)
	}

	resolved, err := reply.provisioned(commandID, email)
	if err != nil {
		return identifier.ID{}, false, unavailable(ctx, err)
	}

	return resolved, true, nil
}

// Create sends normalized identity traits and stable external command only, with no credential.
func (directory *Directory) Create(
	ctx context.Context, commandID identifier.ID, email identity.Email,
) (identifier.ID, error) {
	if !commandID.Valid() || !email.Valid() {
		return identifier.ID{}, errInput
	}

	body, err := json.Marshal(identityRequest{
		SchemaID: schemaID, ExternalID: commandID.String(), State: activeState, Traits: identityTraits{Email: email.String()},
	})
	if err != nil {
		return identifier.ID{}, unavailable(ctx, err)
	}

	reply, status, err := directory.exchange(ctx, http.MethodPost, identitiesPath, "application/json", body)
	if err != nil {
		return identifier.ID{}, err
	}

	if status == http.StatusConflict {
		return identifier.ID{}, application.ErrIdentityCommandConflict
	}

	if status != http.StatusCreated {
		return identifier.ID{}, unavailable(ctx, errProvider)
	}

	created, err := reply.provisioned(commandID, email)
	if err != nil {
		return identifier.ID{}, unavailable(ctx, err)
	}

	return created, nil
}

// Deactivate verifies the provider reached inactive state; missing identity remains explicit.
func (directory *Directory) Deactivate(ctx context.Context, identityID identifier.ID) (bool, error) {
	if !identityID.Valid() {
		return false, errInput
	}

	bounded, cancel := context.WithTimeout(ctx, directory.timeout)
	defer cancel()

	current, found, err := directory.lookupTarget(bounded, identityID)
	if err != nil || !found {
		return false, err
	}

	if current.State == inactiveState {
		return true, nil
	}

	body := []byte(`[{"op":"replace","path":"/state","value":"inactive"}]`)

	reply, status, err := directory.exchange(bounded, http.MethodPatch, identitiesPath+"/"+identityID.String(),
		"application/json-patch+json", body)
	if err != nil {
		return false, err
	}

	if status == http.StatusNotFound {
		return false, nil
	}

	if status != http.StatusOK || !reply.deactivated(identityID) {
		return false, unavailable(bounded, errProvider)
	}

	return true, nil
}

func (directory *Directory) lookupTarget(ctx context.Context, target identifier.ID) (identityReply, bool, error) {
	reply, status, err := directory.exchange(ctx, http.MethodGet, identitiesPath+"/"+target.String(), "", nil)
	if err != nil {
		return identityReply{}, false, err
	}

	if status == http.StatusNotFound {
		return identityReply{ID: "", SchemaID: "", ExternalID: "", State: "", Traits: nil}, false, nil
	}

	if status != http.StatusOK || !reply.target(target) {
		return identityReply{}, false, unavailable(ctx, errProvider)
	}

	return reply, true, nil
}
