//go:build integration

package ory_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOryPrivateConfiguration(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	assert.Equal(t, http.StatusOK, fixture.response(t, fixture.adminURL+"/health/ready").status)
	assert.Equal(t, http.StatusOK, fixture.response(t, fixture.adminURL+"/admin/identities").status)

	redirect := fixture.response(t, fixture.publicURL+"/admin/identities")
	assert.Equal(t, http.StatusTemporaryRedirect, redirect.status)
	assert.Equal(t, fixture.adminURL+"/admin/identities", redirect.location)

	registration := fixture.response(t, fixture.publicURL+"/self-service/registration/api")
	assert.Equal(t, http.StatusBadRequest, registration.status)

	var failure struct {
		Error struct {
			ID string `json:"id"`
		} `json:"error"`
	}

	require.NoError(t, json.Unmarshal(registration.body, &failure))
	assert.Equal(t, "self_service_flow_disabled", failure.Error.ID)
	assert.Equal(t, http.StatusUnauthorized, fixture.response(t, fixture.publicURL+"/sessions/whoami").status)
	fixture.assertDatabaseIsolation(t)
	fixture.database.assertCrossDatabaseDenial(t)
}
