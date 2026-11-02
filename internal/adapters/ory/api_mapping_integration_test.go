//go:build integration

package ory_test

import (
	"fmt"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIProtectedNativeMapping(t *testing.T) {
	t.Parallel()

	fixture := startOryFixture(t)
	account := fixture.createPasswordIdentity(t)
	authenticated := fixture.loginNative(t, account)
	fixture.lockLocalMappings(t)
	endpoint, logs := fixture.startAPI(t)

	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, "").body))
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, authenticated.token).body))

	userID := fixture.createLocalMapping(t, account)
	assertNativeAPIViewer(t, endpoint, authenticated.token, userID, "EDITOR")

	_, err := fixture.database.admin.Exec(t.Context(),
		"UPDATE cms_users SET user_role = 1, email = $2 WHERE id = $1", userID, "local-"+account.email)
	require.NoError(t, err)
	assertNativeAPIViewer(t, endpoint, authenticated.token, userID, "OWNER")

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE cms_users SET active = false WHERE id = $1", userID)
	require.NoError(t, err)
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, authenticated.token).body))

	_, err = fixture.database.admin.Exec(t.Context(), "UPDATE cms_users SET active = true WHERE id = $1", userID)
	require.NoError(t, err)
	assertNativeAPIViewer(t, endpoint, authenticated.token, userID, "OWNER")
	fixture.revokeSession(t, authenticated)
	assert.JSONEq(t, `{"data":{"viewer":null,"again":null}}`,
		string(apiViewerReply(t, endpoint, authenticated.token).body))

	fixture.assertSessionLogsRedacted(t, account, authenticated)

	database, err := url.Parse(fixture.database.apiURL)
	require.NoError(t, err)

	password, present := database.User.Password()
	require.True(t, present)
	require.NotEmpty(t, password)
	assert.Less(t, logs.size(), fixtureLogLimit, "log capture must remain complete")

	for _, value := range []string{
		account.password, account.email, authenticated.token, authenticated.id, fixture.database.apiURL, password,
	} {
		assert.False(t, logs.contains(value), "API logs must not contain synthetic credentials or identity traits")
	}
}

func assertNativeAPIViewer(t *testing.T, endpoint, token, userID, role string) {
	t.Helper()

	expected := fmt.Sprintf(`{"data":{"viewer":{"id":%q,"role":%q},"again":{"id":%q,"role":%q}}}`,
		userID, role, userID, role)
	assert.JSONEq(t, expected, string(apiViewerReply(t, endpoint, token).body))
}
