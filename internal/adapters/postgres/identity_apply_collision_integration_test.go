//go:build integration

package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
)

func TestIdentityJobApplyNeverOverwritesExistingAuthority(t *testing.T) {
	t.Parallel()

	for _, byEmail := range []bool{true, false} {
		t.Run(map[bool]string{true: "email", false: "identity"}[byEmail], func(t *testing.T) {
			t.Parallel()

			fixture := newProvisionApplyFixture(t, 30*time.Second)
			existingID, externalID := collisionIdentityMapping(t, fixture, byEmail)
			applied, err := postgres.NewJobLeaseManager(fixture.connection).ApplyProvision(
				t.Context(), fixture.lease, fixture.input, fixture.remoteID)
			require.ErrorIs(t, err, application.ErrIdentityMappingConflict)
			assert.False(t, applied)
			assert.NotContains(t, err.Error(), fixture.input.Email.String())

			observer := localeConnection(t)
			user, found, err := postgres.NewUserReader(observer).Find(t.Context(), externalID)
			require.NoError(t, err)
			require.True(t, found)
			assert.Equal(t, existingID, user.ID().String())
			assert.Equal(t, identity.Owner, user.Role())
			assert.False(t, user.Active(), "a result must never reactivate a locally disabled mapping")

			var state int16

			err = observer.QueryRow(t.Context(), "SELECT job_state FROM jobs WHERE id = $1", fixture.jobID).Scan(&state)
			require.NoError(t, err)
			assert.EqualValues(t, 2, state)
		})
	}
}

func collisionIdentityMapping(
	t *testing.T, fixture provisionApplyFixture, byEmail bool,
) (string, identifier.ID) {
	t.Helper()

	var mappingID, otherID string

	err := fixture.connection.QueryRow(t.Context(),
		"SELECT uuidv7()::text, gen_random_uuid()::text").Scan(&mappingID, &otherID)
	require.NoError(t, err)
	cleanupMappingFixture(t, fixture.connection, mappingID)

	external, email := fixture.remoteID.String(), "collision-"+otherID+"@example.test"
	if byEmail {
		external, email = otherID, fixture.input.Email.String()
	}

	_, err = fixture.connection.Exec(t.Context(),
		"INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) VALUES ($1, $2, $3, 1, false)",
		mappingID, external, email)
	require.NoError(t, err)
	externalID, err := identifier.Parse(external)
	require.NoError(t, err)

	return mappingID, externalID
}

func cleanupMappingFixture(t *testing.T, connection *pgx.Conn, mappingID string) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer cancel()

		_, cleanupErr := connection.Exec(ctx, "DELETE FROM cms_users WHERE id = $1", mappingID)
		assert.NoError(t, cleanupErr)
	})
}
