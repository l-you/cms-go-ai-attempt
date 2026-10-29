package authproxy

import (
	"net/http"
	"strings"

	"github.com/RevoTale/cms-go/internal/application"
)

func (gateway *Handler) forwardCredentials(outgoing, incoming *http.Request) bool {
	session, valid := gateway.forwardCookies(outgoing, incoming)
	if !valid {
		return false
	}

	if incoming.URL.Path != "/auth/sessions/whoami" {
		return true
	}

	return forwardBearer(outgoing, incoming, session)
}

func (gateway *Handler) forwardCookies(outgoing, incoming *http.Request) (bool, bool) {
	seen := make(map[string]bool, len(gateway.cookies))

	for _, cookie := range incoming.Cookies() {
		if !gateway.allowedCookie(cookie.Name) {
			continue
		}

		_, err := application.NewCookieCredential(cookie.Value)
		if err != nil || seen[cookie.Name] {
			return false, false
		}

		seen[cookie.Name] = true

		outgoing.AddCookie(cookie)
	}

	return seen[gateway.cookies[0]], true
}

func forwardBearer(outgoing, incoming *http.Request, session bool) bool {
	authorization := incoming.Header.Values("Authorization")
	if len(authorization) == 0 {
		return true
	}

	if len(authorization) != 1 || session {
		return false
	}

	scheme, token, found := strings.Cut(authorization[0], " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return false
	}

	credential, err := application.NewBearerCredential(token)
	if err != nil {
		return false
	}

	outgoing.Header.Set("Authorization", "Bearer "+credential.Value())

	return true
}

func (gateway *Handler) allowedCookie(name string) bool {
	for _, allowed := range gateway.cookies {
		if name == allowed {
			return true
		}
	}

	return false
}
