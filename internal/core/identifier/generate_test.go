package identifier_test

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/core/identifier"
)

func TestGenerateUUIDv7Timestamp(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name    string
		instant time.Time
		prefix  [6]byte
	}{
		{"RFC9562", time.UnixMilli(1645557742000), [6]byte{0x01, 0x7f, 0x22, 0xe2, 0x79, 0xb0}},
		{"epoch", time.UnixMilli(0), [6]byte{}},
		{"maximum", time.UnixMilli(281474976710655), [6]byte{255, 255, 255, 255, 255, 255}},
		{"submillisecond", time.UnixMilli(1645557742000).Add(999999 * time.Nanosecond),
			[6]byte{0x01, 0x7f, 0x22, 0xe2, 0x79, 0xb0}},
		{"offset", time.UnixMilli(1645557742000).In(time.FixedZone("fixture", 7200)),
			[6]byte{0x01, 0x7f, 0x22, 0xe2, 0x79, 0xb0}},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			generated, err := identifier.NewV7(test.instant)
			require.NoError(t, err)
			require.True(t, generated.IsV7())
			bytes := generated.Bytes()
			assert.Equal(t, test.prefix[:], bytes[:6])
			assert.Equal(t, byte(7), bytes[6]>>4)
			assert.Equal(t, byte(2), bytes[8]>>6)

			parsed, err := identifier.Parse(generated.String())
			require.NoError(t, err)
			assert.Equal(t, generated, parsed)
		})
	}
}

func TestGenerateUUIDv7RejectsUnrepresentableTime(t *testing.T) {
	t.Parallel()

	for _, instant := range []time.Time{
		{}, time.UnixMilli(-1), time.UnixMilli(0).Add(-time.Nanosecond),
		time.UnixMilli(281474976710656),
		time.Unix(18446744073709551, 616000000), // UnixMilli wraps to zero.
		time.Unix(-18446744073709552, 384000000),
		time.Date(1000000000, time.January, 1, 0, 0, 0, 0, time.UTC),
	} {
		generated, err := identifier.NewV7(instant)
		require.Error(t, err)
		assert.Equal(t, identifier.ID{}, generated)
	}
}

func TestGenerateUUIDv7ConcurrentSameMillisecond(t *testing.T) {
	t.Parallel()

	const workers, perWorker = 8, 64

	type outcome struct {
		generated identifier.ID
		err       error
	}

	results := make(chan outcome, workers*perWorker)

	var group sync.WaitGroup

	instant := time.UnixMilli(1645557742000)

	for range workers {
		group.Go(func() {
			for range perWorker {
				generated, err := identifier.NewV7(instant)
				results <- outcome{generated: generated, err: err}
			}
		})
	}

	group.Wait()
	close(results)

	seen := make(map[identifier.ID]struct{}, workers*perWorker)

	for result := range results {
		require.NoError(t, result.err)
		require.True(t, result.generated.IsV7())
		_, duplicate := seen[result.generated]
		require.False(t, duplicate, "same-millisecond IDs must receive independent entropy")

		seen[result.generated] = struct{}{}
	}

	assert.Len(t, seen, workers*perWorker)
}
