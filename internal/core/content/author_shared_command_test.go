package content_test

import (
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestAuthorSharedCommandCanonicalFingerprints(t *testing.T) {
	t.Parallel()

	commandID, target, userID, sourceID := authorSharedFixture(t)
	profile, err := content.NewAuthorProfile("Ada Author!", userID, identifier.ID{})
	require.NoError(t, err)
	edit, err := content.NewAuthorSharedEdit(commandID, target, profile)
	require.NoError(t, err)
	restore, err := content.NewAuthorSharedRestore(commandID, target, sourceID)
	require.NoError(t, err)
	retire, err := content.NewAuthorSharedRetire(commandID, target)
	require.NoError(t, err)

	assert.Equal(t, commandID, edit.CommandID())
	assert.Equal(t, target, edit.Target())
	assert.Equal(t, profile, edit.Profile())
	assert.Equal(t, sourceID, restore.SourceRevisionID())
	assert.Equal(t, content.AuthorSharedRetire, retire.Action())

	assertSharedFingerprint(t, edit, "70054570a5c1f2c25e057f03ed0616ee5e3a4ddf5fb9a99af97002944215642f")
	assertSharedFingerprint(t, restore, "aada200a4644f668c098312b726694f7500d83aa71ecaf7558c22b0e7937b08f")
	assertSharedFingerprint(t, retire, "f73307163cbe1d21c5fde982b9737d124f70e1f631a61bc42ac3854e3f002565")

	canonical, err := content.NewAuthorProfile("ada-author", userID, identifier.ID{})
	require.NoError(t, err)
	retry, err := content.NewAuthorSharedEdit(sourceID, target, canonical)
	require.NoError(t, err)
	assert.Equal(t, authorSharedFingerprint(t, edit), authorSharedFingerprint(t, retry))

	withAvatar, err := content.NewAuthorProfile("ada-author", userID, sourceID)
	require.NoError(t, err)
	changed, err := content.NewAuthorSharedEdit(commandID, target, withAvatar)
	require.NoError(t, err)
	assert.NotEqual(t, authorSharedFingerprint(t, edit), authorSharedFingerprint(t, changed))

	target.ExpectedVersion++
	later, err := content.NewAuthorSharedRetire(commandID, target)
	require.NoError(t, err)
	assert.NotEqual(t, authorSharedFingerprint(t, retire), authorSharedFingerprint(t, later))
}

func TestAuthorSharedCommandRejectsInvalidPreconditions(t *testing.T) {
	t.Parallel()

	commandID, target, _, _ := authorSharedFixture(t)
	nonV7 := cmsAuthorID(t, "880052ae-d32c-4b56-b82d-0dc711080918")
	_, err := content.NewAuthorSharedRestore(commandID, target, nonV7)
	require.Error(t, err)
	_, err = content.NewAuthorSharedEdit(commandID, target, content.AuthorProfile{})
	require.Error(t, err)
	_, err = content.NewAuthorSharedRetire(identifier.ID{}, target)
	require.Error(t, err)

	wrongAuthor := target
	wrongAuthor.AuthorID = nonV7
	_, err = content.NewAuthorSharedRetire(commandID, wrongAuthor)
	require.Error(t, err)

	target.ExpectedRevisionID = nonV7
	_, err = content.NewAuthorSharedRetire(commandID, target)
	require.Error(t, err)

	_, err = (content.AuthorSharedCommand{}).Fingerprint()
	require.Error(t, err)
}

func authorSharedFixture(t *testing.T) (identifier.ID, content.AuthorSharedTarget, identifier.ID, identifier.ID) {
	t.Helper()

	command := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000001")
	target := content.AuthorSharedTarget{
		AuthorID:           cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000002"),
		ExpectedRevisionID: cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000003"),
		ExpectedVersion:    7,
	}
	user := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000004")
	source := cmsAuthorID(t, "019aa8f1-0000-7000-8000-000000000005")

	return command, target, user, source
}

func assertSharedFingerprint(t *testing.T, command content.AuthorSharedCommand, expected string) {
	t.Helper()

	value := authorSharedFingerprint(t, command)
	assert.Equal(t, expected, hex.EncodeToString(value[:]))
}

func authorSharedFingerprint(t *testing.T, command content.AuthorSharedCommand) [32]byte {
	t.Helper()

	value, err := command.Fingerprint()
	require.NoError(t, err)

	return value
}
