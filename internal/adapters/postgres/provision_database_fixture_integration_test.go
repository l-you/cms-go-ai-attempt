//go:build integration

package postgres_test

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/load"
)

type acceptanceDatabaseFixture struct {
	connection *pgx.Conn
	address    string
}

func (acceptanceDatabaseFixture) String() string { return "[owned CMS database]" }

func (fixture acceptanceDatabaseFixture) GoString() string { return fixture.String() }

type acceptanceMigrationMode uint8

const (
	acceptanceAllMigrations acceptanceMigrationMode = iota + 1
	acceptanceBeforeAuthorAvatar
	acceptanceBeforeAuthorTranslation
	acceptanceBeforeAuthorShared
	acceptanceBeforeTagSearch
	acceptanceBeforeTagCreation
	acceptanceBeforeTagWrite
	acceptanceNextMigration
)

func newAcceptanceDatabaseFixture(t *testing.T) acceptanceDatabaseFixture {
	t.Helper()

	return newAcceptanceDatabaseFixtureAt(t, acceptanceAllMigrations)
}

func newAcceptanceDatabaseFixtureAt(t *testing.T, mode acceptanceMigrationMode) acceptanceDatabaseFixture {
	t.Helper()

	base := os.Getenv("CMS_TEST_DATABASE_URL")
	require.NoError(t, load.ValidateLocalDatabase(base))
	admin := localeConnection(t)
	name := "acceptance_fixture_" + strings.ToLower(rand.Text()[:12])
	_, err := admin.Exec(t.Context(), "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()+" TEMPLATE template0")
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Second)
		defer cancel()

		cleanup, connectError := pgx.Connect(ctx, base)

		require.NoError(t, connectError)

		defer func() { assert.NoError(t, cleanup.Close(ctx)) }()

		_, dropError := cleanup.Exec(ctx, "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
		assert.NoError(t, dropError)
	})

	address, err := url.Parse(base)
	require.NoError(t, err)

	address.Path, address.RawPath = "/"+name, ""

	applyAcceptanceMigrations(t, address.String(), mode)

	connection, err := pgx.Connect(t.Context(), address.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.WithoutCancel(t.Context()), time.Second)
		defer stop()

		assert.NoError(t, connection.Close(cleanup))
	})

	return acceptanceDatabaseFixture{connection: connection, address: address.String()}
}

func applyAcceptanceMigrations(t *testing.T, address string, mode acceptanceMigrationMode) {
	t.Helper()

	environment := make([]string, 0, len(os.Environ())+1)

	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "DATABASE_URL=") {
			environment = append(environment, entry)
		}
	}

	environment = append(environment, "DATABASE_URL="+address)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	command := acceptanceMigrationCommand(ctx, mode)
	require.NotNil(t, command)

	command.Dir, command.Env = "../../..", environment
	require.NoError(t, command.Run(), "owned isolated CMS migration failed")
}

func acceptanceMigrationCommand(ctx context.Context, mode acceptanceMigrationMode) *exec.Cmd {
	switch mode {
	case acceptanceBeforeAuthorAvatar:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "16")
	case acceptanceBeforeAuthorTranslation:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "17")
	case acceptanceBeforeAuthorShared:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "20")
	case acceptanceBeforeTagSearch:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "22")
	case acceptanceBeforeTagCreation:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "23")
	case acceptanceBeforeTagWrite:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "24")
	case acceptanceNextMigration:
		return exec.CommandContext(ctx, "./bin/atlas-community",
			"migrate", "apply", "--env", "local", "--tx-mode", "file", "1")
	case acceptanceAllMigrations:
		return exec.CommandContext(ctx, "./bin/atlas-community", "migrate", "apply", "--env", "local", "--tx-mode", "file")
	default:
		return nil
	}
}
