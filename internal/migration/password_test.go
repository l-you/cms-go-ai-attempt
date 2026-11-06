package migration_test

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/migration"
)

type passwordFixture struct {
	Password string `json:"password"`
	Salt     string `json:"salt"`
	Hash     string `json:"hash"`
	PHC      string `json:"phc"`
}

func TestLegacyPasswordPreservesPayloadSaltAndHash(t *testing.T) {
	t.Parallel()

	fixture := readPayloadPasswordFixture(t)
	credential, err := migration.ConvertPayloadPassword(fixture.Salt, fixture.Hash)
	require.NoError(t, err)
	phc, err := credential.PHC()
	require.NoError(t, err)
	assert.Equal(t, fixture.PHC, phc)

	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		formatted := fmt.Sprintf(verb, credential)
		assert.NotContains(t, formatted, fixture.Salt)
		assert.NotContains(t, formatted, phc)
	}
}

func TestLegacyPasswordRejectsMalformedAndMissingInputs(t *testing.T) {
	t.Parallel()

	fixture := readPayloadPasswordFixture(t)

	for _, test := range []struct{ name, salt, hash string }{
		{"empty salt", "", fixture.Hash},
		{"short salt", fixture.Salt[1:], fixture.Hash},
		{"nonhex salt", "!" + fixture.Salt[1:], fixture.Hash},
		{"empty hash", fixture.Salt, ""},
		{"short hash", fixture.Salt, fixture.Hash[1:]},
		{"nonhex hash", fixture.Salt, "!" + fixture.Hash[1:]},
		{"oversized hash", fixture.Salt, fixture.Hash + strings.Repeat("aa", 1024)},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			credential, err := migration.ConvertPayloadPassword(test.salt, test.hash)
			require.ErrorIs(t, err, migration.ErrInvalidPayloadPassword)
			assert.NotContains(t, err.Error(), fixture.Salt)
			assert.NotContains(t, err.Error(), fixture.Hash)
			assert.Zero(t, credential)

			phc, err := credential.PHC()
			require.ErrorIs(t, err, migration.ErrInvalidPayloadPassword)
			assert.Empty(t, phc)
		})
	}
}

func readPayloadPasswordFixture(t *testing.T) passwordFixture {
	t.Helper()

	data, err := os.ReadFile("../../tests/fixtures/passwords/payload-v3.82.1.json")
	require.NoError(t, err)

	var fixture passwordFixture

	require.NoError(t, json.Unmarshal(data, &fixture))

	return fixture
}
