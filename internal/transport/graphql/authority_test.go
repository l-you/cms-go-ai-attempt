package graphql_test

import (
	"context"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

const authorityDisableMutation = `mutation {
  disableUser(input: {commandId: "880052ae-d32c-4b56-b82d-0dc711080910",
    userId: "017f22e2-79b0-7cc3-98c4-dc0c0c073990"}) { __typename ... on AuthorityDenied { code } }
}`

const authorityRoleMutation = `mutation {
  changeUserRole(input: {commandId: "880052ae-d32c-4b56-b82d-0dc711080910",
    userId: "017f22e2-79b0-7cc3-98c4-dc0c0c073990", role: EDITOR}) {
    __typename ... on AuthorityDenied { code }
  }
}`

type authorityRefusalStore struct{}

func (authorityRefusalStore) TransactAuthority(
	_ context.Context, _ func(application.AuthorityTransaction) error,
) error {
	return application.ErrLastActiveOwner
}

func TestAuthorityMutationsUseOriginAndJobPolicies(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name, query, origin, code string
		role                      identity.Role
		sessions, jobs            int
	}{
		{"disable queues job", authorityDisableMutation, provisionOrigin, "RATE_LIMITED", identity.Owner, 1, 1},
		{"role needs no job", authorityRoleMutation, provisionOrigin, "LAST_ACTIVE_OWNER", identity.Owner, 1, 0},
		{"editor denied", authorityDisableMutation, provisionOrigin, "FORBIDDEN", identity.Editor, 1, 0},
		{"foreign origin", authorityRoleMutation, "http://foreign.example.test", "ORIGIN_FORBIDDEN", identity.Owner, 0, 0},
		{"bad target syntax", strings.Replace(authorityDisableMutation, "017f22e2-79b0-7cc3-98c4-dc0c0c073990",
			"private-not-a-uuid", 1), provisionOrigin, "BAD_REQUEST", identity.Owner, 0, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			options, auth := viewerOptions(t, test.role)
			authority, err := application.NewAuthorityManagement(authorityRefusalStore{})
			require.NoError(t, err)

			options.Authority = authority

			calls := 0
			options.JobBudget = func(netip.Addr, time.Time) bool {
				calls++

				return false
			}
			handler, _ := testHandler(t, options, behaviorRead)
			request := viewerRequest(t, `{"query":`+quoteGraphQL(t, test.query)+`}`)
			request.Header.Set("Origin", test.origin)

			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			assert.Contains(t, response.Body.String(), `"code":"`+test.code+`"`)
			assert.NotContains(t, response.Body.String(), "private-not-a-uuid")
			assert.EqualValues(t, test.sessions, auth.calls.Load())
			assert.Equal(t, test.jobs, calls)
		})
	}
}
