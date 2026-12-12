//go:build integration

package ory_test

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/testfixture/processcoverage"

	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/load"
)

func isolateProvisionCMS(t *testing.T, fixture *oryFixture) (*oryFixture, string) {
	t.Helper()

	base := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NoError(t, load.ValidateLocalDatabase(base))

	owner := fixture.database.admin
	workerRole, password := createFixtureRole(t, owner, "worker_fixture_")
	name := "acceptance_fixture_" + strings.ToLower(rand.Text()[:12])
	quoted := pgx.Identifier{name}.Sanitize()
	_, err := owner.Exec(t.Context(), "CREATE DATABASE "+quoted+" TEMPLATE template0")
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, stop := cleanupContext(t)
		defer stop()

		_, dropErr := owner.Exec(ctx, "DROP DATABASE "+quoted+" WITH (FORCE)")
		assert.NoError(t, dropErr)
	})

	address := isolatedFixtureAddress(t, base, name)
	applyProvisionFixtureSchema(t, address)
	admin, err := pgx.Connect(t.Context(), address)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, stop := cleanupContext(t)
		defer stop()

		assert.NoError(t, admin.Close(ctx))
	})

	grantFixtureAPIAccess(t, admin, fixture.database.apiRole)
	grantPrivateWorkerFixture(t, admin, workerRole)

	isolated := *fixture
	isolated.database.admin = admin
	isolated.database.apiURL = isolatedFixtureAddress(t, fixture.database.apiURL, name)

	return &isolated, fixtureDatabaseURL(t, base, name, workerRole, password)
}

func isolatedFixtureAddress(t *testing.T, address, name string) string {
	t.Helper()

	parsed, err := url.Parse(address)
	require.NoError(t, err)

	parsed.Path, parsed.RawPath = "/"+name, ""

	return parsed.String()
}

func applyProvisionFixtureSchema(t *testing.T, address string) {
	t.Helper()

	ctx, stop := context.WithTimeout(t.Context(), fixtureMigrationTimeout)
	defer stop()

	command := exec.CommandContext(ctx, "./bin/atlas-community", "migrate", "apply", "--env", "local", "--tx-mode", "file")
	command.Dir = "../../.."

	command.Env = append(os.Environ(), "DATABASE_URL="+address)
	require.NoError(t, command.Run(), "owned provision CMS migration failed")
}

func startProvisionAPIProcess(t *testing.T, fixture *oryFixture, settings ...string) (string, *fixtureLogs) {
	t.Helper()

	return startProvisionAPI(t, fixture, "", settings...)
}

func startProvisionAPI(
	t *testing.T, fixture *oryFixture, browserAddress string, settings ...string,
) (string, *fixtureLogs) {
	t.Helper()

	address := browserAddress
	release := func() {}

	if address == "" {
		address, _, release = fixtureAddresses(t)
	}

	defer release()

	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), fixtureProcessDeadline)
	t.Cleanup(cancel)

	command := exec.CommandContext(ctx, "../../../bin/cms-api")
	command.Env = load.ProbeEnvironment(os.Environ(), fixture.database.apiURL, address)
	command.Env = append(command.Env, "CMS_ORY_PUBLIC_ORIGIN="+fixture.publicURL)

	if browserAddress != "" {
		origin := "http://" + address
		command.Env = append(command.Env, "CMS_ENV=test", "CMS_PUBLIC_ORIGIN="+origin, "CMS_ALLOWED_ORIGINS="+origin)
	}

	command.Env = append(command.Env, settings...)

	require.NoError(t, processcoverage.Configure(command, "../../..", os.Getenv("CMS_TEST_COVERAGE_DIR")))

	var logs fixtureLogs

	command.Stdout, command.Stderr = &logs, &logs

	release()
	require.NoError(t, command.Start())

	done := make(chan struct{})

	var waitError error

	go func() {
		waitError = command.Wait()

		close(done)
	}()

	t.Cleanup(func() { stopFixture(t, command, done, &waitError) })

	require.Eventually(t, func() bool { return logs.contains("api.listening") },
		fixtureCleanupTimeout, fixturePollInterval)

	return "http://" + address, &logs
}

func insertIsolatedMapping(t *testing.T, fixture *oryFixture, account fixtureAccount, role identity.Role) string {
	t.Helper()

	var mappingID string

	err := fixture.database.admin.QueryRow(t.Context(),
		"INSERT INTO cms_users (id, ory_identity_id, email, user_role, active) "+
			"VALUES (uuidv7(), $1, $2, $3, true) RETURNING id::text", account.id, account.email, int16(role)).Scan(&mappingID)
	require.NoError(t, err)

	return mappingID
}
