package graphql_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

func TestGraphQLViewerUnmappedInactiveAndRevokedAreAbsentData(t *testing.T) {
	t.Parallel()

	for _, scenario := range []string{"unmapped", "inactive", "revoked"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()

			options, fixture := viewerOptions(t, identity.Editor)

			switch scenario {
			case "unmapped":
				fixture.found = false
			case "inactive":
				user, err := identity.NewUser(fixture.user.ID(), fixture.user.IdentityID(),
					fixture.user.Email(), identity.Editor, false)
				require.NoError(t, err)

				fixture.user = user
			case "revoked":
				fixture.failure = application.ErrUnauthenticated
			}

			handler, _ := testHandler(t, options, behaviorRead)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, viewerRequest(t, `{"query":"{viewer{id role}}"}`))
			assert.Equal(t, http.StatusOK, response.Code)
			assert.JSONEq(t, `{"data":{"viewer":null}}`, response.Body.String())
			assert.EqualValues(t, 1, fixture.calls.Load())
		})
	}
}

func TestGraphQLViewerAcceptsOneSessionCookie(t *testing.T) {
	t.Parallel()

	options, fixture := viewerOptions(t, identity.Editor)
	handler, _ := testHandler(t, options, behaviorRead)
	request := viewerRequest(t, `{"query":"{viewer{id role}}"}`)
	token := request.Header.Get("Authorization")[len("Bearer "):]
	request.Header.Del("Authorization")

	var cookie http.Cookie

	cookie.Name, cookie.Value, cookie.Path = "ory_kratos_session", token, "/"
	cookie.Secure, cookie.HttpOnly, cookie.SameSite = true, true, http.SameSiteLaxMode
	request.AddCookie(&cookie)

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assert.NotContains(t, response.Body.String(), `"errors"`)
	assert.Contains(t, response.Body.String(), `"role":"EDITOR"`)
	assert.EqualValues(t, 1, fixture.calls.Load())
	assert.EqualValues(t, application.CredentialCookie, fixture.kind.Load())
}

func TestGraphQLViewerCanonicalDeadlineCancelsLookup(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		options, fixture := viewerOptions(t, identity.Editor)
		options.Limits.ReadTimeout = time.Second
		fixture.wait = true
		handler, _ := testHandler(t, options, behaviorRead)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, viewerRequest(t, `{"query":"{viewer{id role}}"}`))
		assertClientError(t, response, "REQUEST_TIMEOUT")
		assert.EqualValues(t, 1, fixture.calls.Load())
		assert.True(t, fixture.bounded.Load())
		assert.Zero(t, fixture.lookups.Load())
	})
}

func TestGraphQLViewerMissingCompositionFailsUnavailable(t *testing.T) {
	t.Parallel()

	handler, publicCalls := testHandler(t, testOptions(t), behaviorRead)
	response := serveGraphQL(t, handler, `{"query":"{viewer{id} publicLocales{code}}"}`)
	assertClientError(t, response, "AUTH_UNAVAILABLE")
	assert.Contains(t, response.Body.String(), `"code":"EN_US"`)
	assert.EqualValues(t, 1, publicCalls.Load())
}

func TestGraphQLAuthenticationRequiresBothServiceAndBudget(t *testing.T) {
	t.Parallel()

	for _, missingBudget := range []bool{true, false} {
		options, _ := viewerOptions(t, identity.Editor)
		if missingBudget {
			options.SessionBudget = nil
		} else {
			options.Auth = nil
		}

		service := application.NewLocales(countedLocaleStore{calls: &atomic.Int64{}, behavior: behaviorRead})
		_, err := graphql.NewHandler(service, options)
		require.Error(t, err)
	}
}
