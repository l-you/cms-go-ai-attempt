package authentication_test

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/transport/authentication"
)

func TestCredentialAcceptsOnlyOneUnambiguousSessionForm(t *testing.T) {
	t.Parallel()

	token := rand.Text()
	tests := []struct {
		name    string
		cookies []string
		headers []string
		kind    application.CredentialKind
	}{
		{name: "cookie", cookies: []string{"other=x; ory_kratos_session=" + token},
			headers: nil, kind: application.CredentialCookie},
		{name: "bearer", cookies: nil, headers: []string{"bEaReR " + token}, kind: application.CredentialBearer},
		{name: "absent", cookies: nil, headers: nil, kind: 0},
		{name: "duplicate cookies", cookies: []string{"ory_kratos_session=" + token, "ory_kratos_session=" + token},
			headers: nil, kind: 0},
		{name: "duplicate header", cookies: nil, headers: []string{"Bearer " + token, "Bearer " + token}, kind: 0},
		{name: "ambiguous", cookies: []string{"ory_kratos_session=" + token}, headers: []string{"Bearer " + token}, kind: 0},
		{name: "quoted", cookies: []string{"ory_kratos_session=\"" + token + "\""}, headers: nil, kind: 0},
		{name: "bad token space", cookies: nil, headers: []string{"Bearer  " + token}, kind: 0},
		{name: "empty header plus cookie", cookies: []string{"ory_kratos_session=" + token}, headers: []string{""}, kind: 0},
		{name: "broken duplicate", cookies: []string{"ory_kratos_session=" + token + "; ory_kratos_session"},
			headers: nil, kind: 0},
		{name: "trailing cookie space", cookies: []string{"ory_kratos_session=" + token + " "}, headers: nil, kind: 0},
		{name: "wrong scheme", cookies: nil, headers: []string{"Basic " + token}, kind: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/graphql", nil)
			for _, cookie := range test.cookies {
				request.Header.Add("Cookie", cookie)
			}

			for _, header := range test.headers {
				request.Header.Add("Authorization", header)
			}

			credential := authentication.ReadCredential(request)
			assert.Equal(t, test.kind, credential.Kind())
			assert.Equal(t, test.kind != 0, credential.Valid())

			if credential.Valid() {
				assert.Equal(t, 1, subtle.ConstantTimeCompare([]byte(credential.Value()), []byte(token)))
			}
		})
	}
}
