//go:build integration

package ory_test

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/admin"
	"github.com/RevoTale/cms-go/internal/adapters/postgres"
	"github.com/RevoTale/cms-go/internal/application"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/core/jobs"
)

type nativeIdentityWork struct {
	connection *pgx.Conn
	lease      jobs.Lease
	input      jobs.ProvisionIdentityInput
}

func (fixture *oryFixture) provisionWork(t *testing.T) nativeIdentityWork {
	t.Helper()

	return fixture.provisionWorkFor(t, 30*time.Second)
}

func (fixture *oryFixture) provisionWorkFor(t *testing.T, grant time.Duration) nativeIdentityWork {
	t.Helper()

	fixture.lockLocalMappings(t)

	var jobID, commandUUID string

	err := fixture.database.admin.QueryRow(t.Context(),
		"SELECT uuidv7()::text, uuidv7()::text").Scan(&jobID, &commandUUID)
	require.NoError(t, err)

	email := strings.ToLower(rand.Text()) + "@example.test"
	cleanupNativeIdentityWork(t, jobID, email)
	_, err = fixture.database.admin.Exec(t.Context(),
		"INSERT INTO jobs (id, job_kind, semantic_key, payload) VALUES ($1, 9, $2, "+
			"jsonb_build_object('commandId', $3::text, 'email', $2::text, 'role', 2))", jobID, email, commandUUID)
	require.NoError(t, err)

	connection := identityWorkConnection(t)
	duration, err := jobs.NewLeaseDuration(grant)
	require.NoError(t, err)
	lease, found, err := postgres.NewJobClaimer(connection).Claim(t.Context(), jobs.ProvisionIdentity, duration)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, jobID, lease.Snapshot().JobID.String())

	commandID, err := identifier.Parse(commandUUID)
	require.NoError(t, err)
	mailbox, err := identity.ParseEmail(email)
	require.NoError(t, err)

	return nativeIdentityWork{
		connection: connection, lease: lease,
		input: jobs.ProvisionIdentityInput{CommandID: commandID, Email: mailbox, Role: identity.Editor},
	}
}

func identityWorkConnection(t *testing.T) *pgx.Conn {
	t.Helper()

	connection, err := pgx.Connect(t.Context(), os.Getenv("CMS_TEST_DATABASE_URL"))
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	return connection
}

func cleanupNativeIdentityWork(t *testing.T, jobID, email string) {
	t.Helper()

	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		connection, err := pgx.Connect(ctx, os.Getenv("CMS_TEST_DATABASE_URL"))
		require.NoError(t, err)

		defer func() { assert.NoError(t, connection.Close(ctx)) }()

		_, err = connection.Exec(ctx, "DELETE FROM jobs WHERE id = $1", jobID)
		assert.NoError(t, err)

		if email != "" {
			_, err = connection.Exec(ctx, "DELETE FROM cms_users WHERE email = $1", email)
			assert.NoError(t, err)
		}
	})
}

func identityExecutor(t *testing.T, connection *pgx.Conn, origin string) *application.IdentityExecutor {
	t.Helper()

	directory, err := admin.NewDirectory(origin, time.Second)
	require.NoError(t, err)
	t.Cleanup(directory.CloseIdleConnections)

	manager := postgres.NewJobLeaseManager(connection)
	executor, err := application.NewIdentityExecutor(application.IdentityExecutorOptions{
		Reader: manager, Dispatcher: manager, Directory: directory, Results: manager, Completer: manager,
	})
	require.NoError(t, err)

	return executor
}
