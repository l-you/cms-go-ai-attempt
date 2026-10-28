package identifier_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestUUIDParsing(t *testing.T) {
	t.Parallel()

	const canonical = "017f22e2-79b0-7cc3-98c4-dc0c0c07398f"
	for _, value := range []string{canonical, strings.ToUpper(canonical)} {
		result, err := identifier.Parse(value)
		require.NoError(t, err)
		assert.Equal(t, canonical, result.String())
		assert.True(t, result.Valid())
		assert.True(t, result.IsV7())
	}

	external, err := identifier.Parse("880052ae-d32c-4b56-b82d-0dc711080910")
	require.NoError(t, err)
	assert.True(t, external.Valid())
	assert.False(t, external.IsV7(), "Ory identity UUIDs are external identifiers, not CMS v7 IDs")
}

func TestUUIDRejectsInvalid(t *testing.T) {
	t.Parallel()

	for _, value := range []string{
		"017f22e2-79b0-7cc3-98c4-dc0c0c07398-",
		"", "00000000-0000-0000-0000-000000000000", "ffffffff-ffff-ffff-ffff-ffffffffffff",
		"017f22e2-79b0-0cc3-98c4-dc0c0c07398f", "017f22e2-79b0-9cc3-98c4-dc0c0c07398f",
		"017f22e2-79b0-7cc3-18c4-dc0c0c07398f", "017f22e2-79b0-7cc3-d8c4-dc0c0c07398f",
		"017f22e279b07cc398c4dc0c0c07398f", "017f22e2_79b0-7cc3-98c4-dc0c0c07398f",
		"017f22e2-79b0-7cc3-98c4-dc0c0c07398z", " 017f22e2-79b0-7cc3-98c4-dc0c0c07398f",
	} {
		result, err := identifier.Parse(value)
		require.Error(t, err)
		assert.False(t, result.Valid())
		assert.False(t, result.IsV7())
	}
}

func TestUUIDBytesAreValueCopies(t *testing.T) {
	t.Parallel()

	result, err := identifier.Parse("017f22e2-79b0-7cc3-98c4-dc0c0c07398f")
	require.NoError(t, err)

	bytes := result.Bytes()
	restored, err := identifier.FromBytes(bytes)
	require.NoError(t, err)
	assert.Equal(t, result, restored)

	bytes[0] = 0
	assert.NotEqual(t, bytes, result.Bytes())

	var zero [16]byte

	_, err = identifier.FromBytes(zero)
	require.Error(t, err)
}
