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
	acceptanceBeforePostPublish
	acceptanceBeforePostSearch
	acceptanceBeforePostLiveReferences
	acceptanceBeforePostAuthorReferences
	acceptanceBeforePublishedLinkReferences
	acceptanceBeforeMediaUploadIntents
	acceptanceBeforeUploadFinalization
	acceptanceBeforeMediaCompletion
	acceptanceBeforeMediaTranslation
	acceptanceBeforeMediaInitialText
	acceptanceBeforeMediaCommands
	acceptanceBeforeMediaReferences
	acceptanceBeforeMediaDelete
	acceptanceBeforeBlobSchedule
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
	count, known := map[acceptanceMigrationMode]string{
		acceptanceBeforeAuthorAvatar:            "16",
		acceptanceBeforeAuthorTranslation:       "17",
		acceptanceBeforeAuthorShared:            "20",
		acceptanceBeforeTagSearch:               "22",
		acceptanceBeforeTagCreation:             "23",
		acceptanceBeforeTagWrite:                "24",
		acceptanceBeforePostPublish:             "41",
		acceptanceBeforePostSearch:              "42",
		acceptanceBeforePostLiveReferences:      "51",
		acceptanceBeforePostAuthorReferences:    "53",
		acceptanceBeforePublishedLinkReferences: "54",
		acceptanceBeforeMediaUploadIntents:      "55",
		acceptanceBeforeUploadFinalization:      "56",
		acceptanceBeforeMediaCompletion:         "57",
		acceptanceBeforeMediaTranslation:        "59",
		acceptanceBeforeMediaInitialText:        "60",
		acceptanceBeforeMediaCommands:           "61",
		acceptanceBeforeMediaReferences:         "63",
		acceptanceBeforeMediaDelete:             "64",
		acceptanceBeforeBlobSchedule:            "65",
		acceptanceNextMigration:                 "1",
		acceptanceAllMigrations:                 "",
	}[mode]
	if !known {
		return nil
	}

	args := []string{"migrate", "apply", "--env", "local", "--tx-mode", "file"}
	if count != "" {
		args = append(args, count)
	}

	return exec.CommandContext(ctx, "./bin/atlas-community", args...)
}
