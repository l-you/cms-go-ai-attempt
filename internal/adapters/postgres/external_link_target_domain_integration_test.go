//go:build integration

package postgres_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/idnahost"
	"github.com/RevoTale/cms-go/internal/application"
)

func TestExternalLinkTargetDomainMatchesCoreNormalForm(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)

	for _, raw := range []string{
		"HTTPS://Example.com:443", "https://example.com:/", "https://example.com:00443/a",
		"https://example.com/a/./b/../c/", "https://example.com/a//b",
		"https://example.com/a%2fb?b=2&a=1&a=3#Part", "https://example.com/?q=%7e%2f+%20#%7e%2f",
		"https://example.com/?", "https://example.com/#", "https://example.com/Назва?q=Назва#Розділ",
		"https://BÜCHER.example/", "https://[2001:0DB8::1]:443/a",
		"https://[::ffff:192.0.2.1]/", "https://127.0.0.1:8443/", "https://example.com./",
		"https://example.com/" + strings.Repeat("long-target-", 8000),
	} {
		target, err := application.NormalizeExternalLinkTarget(raw, idnahost.ASCII)
		require.NoError(t, err, "candidate prefix %q", raw[:min(len(raw), 80)])

		var stored string

		err = database.connection.QueryRow(t.Context(), "SELECT $1::public.https_target::text", target.String()).
			Scan(&stored)
		require.NoError(t, err)
		assert.Equal(t, target.String(), stored)

		if raw != target.String() {
			_, err = database.connection.Exec(t.Context(), "SELECT $1::public.https_target", raw)
			requireJobSQLState(t, err, "23514")
		}
	}

	var nullable bool

	err := database.connection.QueryRow(t.Context(), "SELECT NULL::public.https_target IS NULL").Scan(&nullable)
	require.NoError(t, err)
	assert.True(t, nullable, "owning columns, not the scalar domain, require NOT NULL")
}

func TestExternalLinkTargetDomainRejectsNoncanonicalAndMalformedValues(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)

	for _, raw := range []string{
		"", "/relative", "http://example.com/", "https://example.com", "https:example.com/",
		"https://user@example.com/", "https://user:secret@example.com/",
		"https://EXAMPLE.com/", "https://example.com:443/", "https://example.com:/",
		"https://example.com:00443/", "https://example.com:0/", "https://example.com:65536/",
		"https://[2001:0DB8::1]/", "https://[127.0.0.1]/", "https://[fe80::1%25eth0]/",
		"https://exa_mple.com/", "https://-example.com/", "https://example..com/",
		"https://example.com../", "https://bücher.example/", "https://example.com/a/../b",
		"https://example.com/%2E", "https://example.com/%7e", "https://example.com/?q=%41",
		"https://example.com/?q=%zz", "https://example.com/?q=%", "https://example.com/a b",
		"https://example.com/a\\b", "https://example.com/#a#b", "https://example.com/?q=[]",
		"https://" + strings.Repeat("a", 64) + ".example/",
	} {
		_, err := database.connection.Exec(t.Context(), "SELECT $1::public.https_target", raw)
		requireJobSQLState(t, err, "23514")
	}
}

func TestExternalLinkTargetDomainMatchesAllPercentOctets(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)

	for octet := range 256 {
		for _, pattern := range []string{
			"https://example.com/%%%02X",
			"https://example.com/?q=%%%02X",
			"https://example.com/#%%%02X",
		} {
			raw := fmt.Sprintf(pattern, octet)
			target, err := application.NormalizeExternalLinkTarget(raw, idnahost.ASCII)
			require.NoError(t, err)

			var stored string

			err = database.connection.QueryRow(t.Context(), "SELECT $1::public.https_target::text", target.String()).
				Scan(&stored)
			require.NoError(t, err)
			assert.Equal(t, target.String(), stored)

			if raw != target.String() {
				_, err = database.connection.Exec(t.Context(), "SELECT $1::public.https_target", raw)
				requireJobSQLState(t, err, "23514")
			}
		}
	}
}

func TestExternalLinkTargetDomainValidatesStoredAssignments(t *testing.T) {
	t.Parallel()

	database := newAcceptanceDatabaseFixture(t)
	_, err := database.connection.Exec(t.Context(), `CREATE TEMP TABLE target_domain_fixture (
        id uuid PRIMARY KEY DEFAULT uuidv7(), target public.https_target NOT NULL)`)
	require.NoError(t, err)
	_, err = database.connection.Exec(t.Context(),
		"INSERT INTO target_domain_fixture (target) VALUES ('https://example.com/')")
	require.NoError(t, err)
	_, err = database.connection.Exec(t.Context(),
		"UPDATE target_domain_fixture SET target = 'https://EXAMPLE.com/'")
	requireJobSQLState(t, err, "23514")
	_, err = database.connection.Exec(t.Context(),
		"INSERT INTO target_domain_fixture (target) VALUES (NULL::public.https_target)")
	requireJobSQLState(t, err, "23502")

	var retained string

	err = database.connection.QueryRow(t.Context(), "SELECT target::text FROM target_domain_fixture").Scan(&retained)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/", retained)
}
