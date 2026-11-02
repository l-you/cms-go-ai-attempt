//go:build integration

package ory_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestIdentityDirectoryNeverDeactivatesForeignSchema(t *testing.T) {
	t.Parallel()

	fixture := startOryFixtureWithSchema(t, "external")
	created := fixture.postJSON(t, fixture.adminURL+"/admin/identities",
		[]byte(`{"schema_id":"external","state":"active","traits":{"email":"foreign@example.test"}}`))
	require.Equal(t, http.StatusCreated, created.status)

	var identity struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}

	require.NoError(t, json.Unmarshal(created.body, &identity))
	target, err := identifier.Parse(identity.ID)
	require.NoError(t, err)
	directory, err := admin.NewDirectory(fixture.adminURL, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)
	changed, err := directory.Deactivate(t.Context(), target)
	require.ErrorIs(t, err, application.ErrIdentityAdministrationUnavailable)
	assert.False(t, changed)

	observed := fixture.response(t, fixture.adminURL+"/admin/identities/"+identity.ID)
	require.Equal(t, http.StatusOK, observed.status)
	require.NoError(t, json.Unmarshal(observed.body, &identity))
	assert.Equal(t, "active", identity.State, "schema rejection must happen before any provider mutation")
}
