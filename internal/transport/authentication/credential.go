// Package authentication binds opaque HTTP credentials and shared quotas to application authorization.
package authentication

import (
	"net/http"
	"strings"

	"github.com/RevoTale/cms-go/internal/application"
)

const (
	sessionCookieName    = "ory_kratos_session"
	rejectedSessionForms = 2
)

// ReadCredential fails closed for malformed, duplicated or mixed session forms without rejecting public reads.
func ReadCredential(request *http.Request) application.Credential {
	var absent application.Credential

	if request == nil {
		return absent
	}

	cookie, count := readSessionCookie(request)
	headers := request.Header.Values("Authorization")

	switch {
	case count > 1 || len(headers) > 1:
		return absent
	case count != 0 && len(headers) != 0:
		return absent
	case count != 0:
		return cookie
	case len(headers) != 0:
		return readBearer(headers[0])
	default:
		return absent
	}
}

func readBearer(header string) application.Credential {
	var absent application.Credential

	scheme, value, separated := strings.Cut(header, " ")
	if !separated || !strings.EqualFold(scheme, "Bearer") {
		return absent
	}

	credential, err := application.NewBearerCredential(value)
	if err != nil {
		return absent
	}

	return credential
}

func readSessionCookie(request *http.Request) (application.Credential, int) {
	var credential application.Credential

	count := 0

	for _, header := range request.Header.Values("Cookie") {
		for part := range strings.SplitSeq(header, ";") {
			name, value, separated := strings.Cut(strings.TrimLeft(part, " \t"), "=")
			if strings.TrimSpace(name) != sessionCookieName {
				continue
			}

			count++

			if !separated || name != sessionCookieName {
				return application.Credential{}, rejectedSessionForms
			}

			parsed, err := application.NewCookieCredential(value)
			if err != nil {
				return application.Credential{}, rejectedSessionForms
			}

			credential = parsed
		}
	}

	return credential, count
}
