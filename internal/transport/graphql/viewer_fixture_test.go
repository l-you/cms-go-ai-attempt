package graphql_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

type viewerAuthFixture struct {
	verified  application.VerifiedIdentity
	user      identity.User
	found     bool
	permitted bool
	failure   error
	wait      bool
	calls     atomic.Int32
	lookups   atomic.Int32
	quotas    atomic.Int32
	bounded   atomic.Bool
	kind      atomic.Uint32
}

func viewerOptions(t *testing.T, role identity.Role) (graphql.Options, *viewerAuthFixture) {
	t.Helper()

	externalID, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	localID, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)
	email, err := identity.ParseEmail("editor@example.test")
	require.NoError(t, err)
	user, err := identity.NewUser(localID, externalID, email, role, true)
	require.NoError(t, err)

	var fixture viewerAuthFixture

	fixture.verified = application.VerifiedIdentity{ID: externalID, Email: email}
	fixture.user, fixture.found, fixture.permitted = user, true, true
	service, err := application.NewAuth(&fixture, &fixture)
	require.NoError(t, err)
	options := testOptions(t)
	options.Auth = service
	options.SessionBudget = fixture.admit

	return options, &fixture
}

func (fixture *viewerAuthFixture) Verify(ctx context.Context, credential application.Credential) (
	application.VerifiedIdentity, error,
) {
	fixture.calls.Add(1)
	fixture.kind.Store(uint32(credential.Kind()))

	_, bounded := ctx.Deadline()
	fixture.bounded.Store(bounded)

	if fixture.wait {
		<-ctx.Done()

		return application.VerifiedIdentity{}, fmt.Errorf("viewer fixture canceled: %w", ctx.Err())
	}

	return fixture.verified, fixture.failure
}

func (fixture *viewerAuthFixture) Find(_ context.Context, _ identifier.ID) (identity.User, bool, error) {
	fixture.lookups.Add(1)

	return fixture.user, fixture.found, nil
}

func (fixture *viewerAuthFixture) admit(_ netip.Addr, _ time.Time) bool {
	fixture.quotas.Add(1)

	return fixture.permitted
}

func viewerRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+rand.Text())

	return request
}
