package authproxy_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/transport/authproxy"
)

func TestRoutePolicyAllowsRequiredBrowserMethods(t *testing.T) {
	t.Parallel()

	tests := []struct {
		path    string
		methods []string
		class   authproxy.RouteClass
	}{
		{path: "/self-service/login/browser", methods: []string{http.MethodGet}, class: authproxy.FlowInit},
		{path: "/self-service/settings/browser", methods: []string{http.MethodGet}, class: authproxy.FlowInit},
		{path: "/self-service/recovery/browser", methods: []string{http.MethodGet}, class: authproxy.FlowInit},
		{path: "/self-service/verification/browser", methods: []string{http.MethodGet}, class: authproxy.FlowInit},
		{path: "/self-service/logout/browser", methods: []string{http.MethodGet}, class: authproxy.FlowInit},
		{path: "/self-service/login", methods: []string{http.MethodPost}, class: authproxy.LoginSubmit},
		{path: "/self-service/settings", methods: []string{http.MethodGet, http.MethodPost}, class: authproxy.AccountSubmit},
		{path: "/self-service/recovery", methods: []string{http.MethodGet, http.MethodPost}, class: authproxy.RecoverySubmit},
		{path: "/self-service/verification", methods: []string{http.MethodGet, http.MethodPost},
			class: authproxy.RecoverySubmit},
		{path: "/self-service/logout", methods: []string{http.MethodGet}, class: authproxy.LogoutSubmit},
		{path: "/sessions/whoami", methods: []string{http.MethodGet}, class: authproxy.SessionRead},
		{path: "/schemas/cms", methods: []string{http.MethodGet}, class: authproxy.FlowRead},
		{path: "/self-service/errors", methods: []string{http.MethodGet}, class: authproxy.FlowRead},
	}

	for _, test := range tests {
		for _, method := range test.methods {
			t.Run(method+test.path, func(t *testing.T) {
				t.Parallel()

				class, allowed := authproxy.Classify(method, "/auth"+test.path)
				assert.True(t, allowed)
				assert.Equal(t, test.class, class)
			})
		}
	}
}

func TestRoutePolicyAllowsOnlyFlowReads(t *testing.T) {
	t.Parallel()

	for _, flow := range []string{"login", "settings", "recovery", "verification"} {
		t.Run(flow, func(t *testing.T) {
			t.Parallel()

			path := "/auth/self-service/" + flow + "/flows"
			class, allowed := authproxy.Classify(http.MethodGet, path)
			assert.True(t, allowed)
			assert.Equal(t, authproxy.FlowRead, class)

			_, allowed = authproxy.Classify(http.MethodPost, path)
			assert.False(t, allowed)
		})
	}
}

func TestRoutePolicyDeniesPrivateNativeAndUnneededPaths(t *testing.T) {
	t.Parallel()

	paths := []string{
		"", "/", "/auth", "/auth/", "/sessions/whoami", "/auth/admin/identities",
		"/auth/identities", "/auth/identities/user/sessions", "/auth/sessions", "/auth/sessions/id",
		"/auth/self-service/login/api", "/auth/self-service/settings/api",
		"/auth/self-service/recovery/api", "/auth/self-service/verification/api", "/auth/self-service/logout/api",
		"/auth/self-service/registration/browser", "/auth/self-service/registration", "/auth/health/ready",
		"/auth/schemas", "/auth/admin/schemas/cms", "/auth/schemas/other",
		"/auth//sessions/whoami", "/auth/./sessions/whoami", "/auth/../sessions/whoami",
		"/auth/%73essions/whoami", "/auth/sessions%2fwhoami", "/auth/sessions\\whoami",
		"/auth/sessions/whoami/", "/auth/sessions/whoami?token=secret",
	}

	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			t.Parallel()

			for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete,
				http.MethodPatch, http.MethodPut, http.MethodOptions, http.MethodHead, http.MethodTrace} {
				class, allowed := authproxy.Classify(method, path)
				assert.False(t, allowed)
				assert.Zero(t, class)
			}
		})
	}
}

func TestRoutePolicyRejectsExtraWhoamiMethods(t *testing.T) {
	t.Parallel()

	for _, method := range []string{http.MethodPost, http.MethodHead, http.MethodOptions, http.MethodDelete,
		http.MethodPut, http.MethodPatch, http.MethodTrace, http.MethodConnect} {
		class, allowed := authproxy.Classify(method, "/auth/sessions/whoami")
		assert.False(t, allowed)
		assert.Zero(t, class)
	}
}
