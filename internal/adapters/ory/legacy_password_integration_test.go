//go:build integration

package ory_test

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/ory/importer"
	"github.com/RevoTale/cms-go/internal/core/identifier"
	"github.com/RevoTale/cms-go/internal/core/identity"
	"github.com/RevoTale/cms-go/internal/migration"
)

func TestLegacyPasswordNativeImportAndRehash(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	vector := readLegacyCredentialVector(t)
	credential, err := migration.ConvertPayloadPassword(vector.Salt, vector.Hash)
	require.NoError(t, err)
	service, err := importer.New(fixture.adminURL, 3*time.Second)
	require.NoError(t, err)
	t.Cleanup(service.CloseIdleConnections)

	command, err := identifier.NewV7(time.Now())
	require.NoError(t, err)
	mailbox, err := identity.ParseEmail(strings.ToLower(rand.Text()) + "@example.test")
	require.NoError(t, err)
	created, err := service.Create(t.Context(), command, mailbox, credential)
	require.NoError(t, err)
	require.True(t, created.Valid())

	account := fixtureAccount{id: created.String(), email: mailbox.String(), password: vector.Password}
	connection := legacyCredentialDatabase(t, fixture)
	require.False(t, persistedBcrypt(t, connection, account.id, vector.PHC))

	wrong := account
	wrong.password += "-wrong"
	require.Equal(t, http.StatusBadRequest, fixture.passwordLoginReply(t, wrong).status)
	require.False(t, persistedBcrypt(t, connection, account.id, vector.PHC))

	authenticated := fixture.loginNative(t, account)
	require.True(t, persistedBcrypt(t, connection, account.id, vector.PHC))
	require.Equal(t, http.StatusOK, fixture.authorizedWhoami(t, authenticated.token).status)
	require.Equal(t, http.StatusBadRequest, fixture.passwordLoginReply(t, wrong).status)

	_, err = service.Create(t.Context(), command, mailbox, credential)
	require.ErrorIs(t, err, importer.ErrConflict)
	require.True(t, persistedBcrypt(t, connection, account.id, vector.PHC))
	fixture.assertSessionLogsRedacted(t, account, authenticated)
	assert.False(t, fixture.logs.contains(vector.PHC))
	assert.False(t, fixture.logs.contains(vector.Hash))
}

type legacyCredentialVector struct {
	Password string `json:"password"`
	Salt     string `json:"salt"`
	Hash     string `json:"hash"`
	PHC      string `json:"phc"`
}

func readLegacyCredentialVector(t *testing.T) legacyCredentialVector {
	t.Helper()

	data, err := os.ReadFile("../../../tests/fixtures/passwords/payload-v3.82.1.json")
	require.NoError(t, err)

	var vector legacyCredentialVector

	require.NoError(t, json.Unmarshal(data, &vector))

	return vector
}

func legacyCredentialDatabase(t *testing.T, fixture *oryFixture) *pgx.Conn {
	t.Helper()

	connection, err := pgx.Connect(t.Context(), fixture.database.oryURL)
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := cleanupContext(t)
		defer cancel()

		assert.NoError(t, connection.Close(ctx))
	})

	return connection
}

func persistedBcrypt(t *testing.T, connection *pgx.Conn, target, expectedPHC string) bool {
	t.Helper()

	var legacy, current bool

	err := connection.QueryRow(t.Context(),
		"SELECT config->>'hashed_password' = $2, (config->>'hashed_password') ~ '^[$]2[aby][$]12[$]' "+
			"FROM identity_credentials WHERE identity_id = $1", target, expectedPHC).Scan(&legacy, &current)
	require.NoError(t, err)
	require.NotEqual(t, legacy, current, "must store either the exact legacy PHC or the configured bcrypt hash")

	return current
}
