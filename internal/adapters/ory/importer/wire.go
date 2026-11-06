package importer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/RevoTale/cms-go/internal/adapters/ory/internal/adminhttp"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const (
	cmsSchema      = "cms"
	activeIdentity = "active"
)

type identityTraits struct {
	Email string `json:"email"`
}

type passwordConfig struct {
	HashedPassword string `json:"hashed_password"`
}

type identityCredentials struct {
	Password passwordCredential `json:"password"`
}

type passwordCredential struct {
	Config passwordConfig `json:"config"`
}

type importRequest struct {
	SchemaID    string              `json:"schema_id"`
	ExternalID  string              `json:"external_id"`
	State       string              `json:"state"`
	Traits      identityTraits      `json:"traits"`
	Credentials identityCredentials `json:"credentials"`
}

func newImportRequest(externalID, email, phc string) importRequest {
	return importRequest{
		SchemaID: cmsSchema, ExternalID: externalID, State: activeIdentity, Traits: identityTraits{Email: email},
		Credentials: identityCredentials{Password: passwordCredential{Config: passwordConfig{HashedPassword: phc}}},
	}
}

type importReply struct {
	ID         string         `json:"id"`
	SchemaID   string         `json:"schema_id"`
	ExternalID string         `json:"external_id"`
	State      string         `json:"state"`
	Traits     identityTraits `json:"traits"`
}

func importedIdentity(
	ctx context.Context, response *http.Response, external identifier.ID, email identity.Email,
) (identifier.ID, error) {
	body, readErr := io.ReadAll(io.LimitReader(response.Body, adminhttp.MaximumResponseBytes+1))
	closeErr := response.Body.Close()

	defer clear(body)

	failure := errors.Join(ctx.Err(), readErr, closeErr)
	if failure != nil {
		return identifier.ID{}, sanitizedTransportError(failure)
	}

	if len(body) > adminhttp.MaximumResponseBytes {
		return identifier.ID{}, ErrUnavailable
	}

	if response.StatusCode == http.StatusConflict {
		return identifier.ID{}, ErrConflict
	}

	mediaType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if response.StatusCode != http.StatusCreated || err != nil || mediaType != "application/json" {
		return identifier.ID{}, ErrUnavailable
	}

	return parseImportedIdentity(body, external, email)
}

func parseImportedIdentity(body []byte, external identifier.ID, email identity.Email) (identifier.ID, error) {
	var reply importReply

	err := json.Unmarshal(body, &reply)
	if err != nil || reply.SchemaID != cmsSchema || reply.State != activeIdentity ||
		reply.ExternalID != external.String() || reply.Traits.Email != email.String() {
		return identifier.ID{}, ErrUnavailable
	}

	created, err := identifier.Parse(reply.ID)
	if err != nil {
		return identifier.ID{}, ErrUnavailable
	}

	return created, nil
}
