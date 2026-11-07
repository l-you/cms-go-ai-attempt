package graphql_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/locale"
	"github.com/RevoTale/cms-go/internal/transport/graphql"
)

func TestOperationDeadlinePreservesCompletedResponseAfterCancellation(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	handler, err := graphql.NewHandler(application.NewLocales(cancelingLocaleStore{cancel: cancel}), testOptions(t))
	require.NoError(t, err)

	request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/graphql",
		strings.NewReader(`{"query":"{publicLocales{code}}"}`))
	request.Header.Set("Content-Type", "application/json")

	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assert.JSONEq(t, `{"data":{"publicLocales":[{"code":"EN_US"}]}}`, response.Body.String())
	assert.ErrorIs(t, ctx.Err(), context.Canceled)
}

type cancelingLocaleStore struct {
	cancel context.CancelFunc
}

func (store cancelingLocaleStore) List(context.Context) ([]locale.Locale, error) {
	store.cancel()

	return []locale.Locale{{Code: locale.English, Enabled: true, IsDefault: true, DisplayName: "English"}}, nil
}
