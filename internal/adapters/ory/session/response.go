package session

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

type sessionReply struct {
	ID        string         `json:"id"`
	Active    bool           `json:"active"`
	ExpiresAt time.Time      `json:"expires_at"`
	Identity  *identityReply `json:"identity"`
}

type identityReply struct {
	ID       string `json:"id"`
	State    string `json:"state"`
	SchemaID string `json:"schema_id"`
	Traits   struct {
		Email string `json:"email"`
	} `json:"traits"`
}

func decodeIdentity(ctx context.Context, reader io.Reader) (application.VerifiedIdentity, error) {
	body, err := io.ReadAll(io.LimitReader(reader, maximumResponseBytes+1))
	if err != nil || len(body) > maximumResponseBytes {
		return application.VerifiedIdentity{}, unavailable(ctx)
	}

	var reply sessionReply

	err = json.Unmarshal(body, &reply)
	if err != nil {
		return application.VerifiedIdentity{}, unavailable(ctx)
	}

	return reply.verified(ctx)
}

func (reply sessionReply) verified(ctx context.Context) (application.VerifiedIdentity, error) {
	if !reply.Active || !reply.ExpiresAt.After(time.Now()) || reply.Identity == nil ||
		reply.Identity.State != "active" || reply.Identity.SchemaID != "cms" {
		return application.VerifiedIdentity{}, application.ErrUnauthenticated
	}

	_, err := identifier.Parse(reply.ID)
	if err != nil {
		return application.VerifiedIdentity{}, application.ErrUnauthenticated
	}

	identityID, err := identifier.Parse(reply.Identity.ID)
	if err != nil {
		return application.VerifiedIdentity{}, application.ErrUnauthenticated
	}

	email, err := identity.ParseEmail(reply.Identity.Traits.Email)
	if err != nil {
		return application.VerifiedIdentity{}, application.ErrUnauthenticated
	}

	if ctx.Err() != nil {
		return application.VerifiedIdentity{}, unavailable(ctx)
	}

	return application.VerifiedIdentity{ID: identityID, Email: email}, nil
}
