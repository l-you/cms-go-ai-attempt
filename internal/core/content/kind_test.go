package content_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/core/content"
)

func TestKindFromContent(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
		want content.PostKind
	}{
		{name: "short ASCII", body: strings.Repeat("a", 254), want: content.KindShort},
		{name: "long ASCII boundary", body: strings.Repeat("a", 255), want: content.KindLong},
		{name: "short Ukrainian", body: strings.Repeat("ї", 254), want: content.KindShort},
		{name: "long Ukrainian boundary", body: strings.Repeat("ї", 255), want: content.KindLong},
		{name: "short emoji", body: strings.Repeat("🙂", 254), want: content.KindShort},
		{name: "long emoji boundary", body: strings.Repeat("🙂", 255), want: content.KindLong},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.want, content.KindFromContent(test.body))
		})
	}
}

func TestKindNumericValues(t *testing.T) {
	t.Parallel()

	assert.EqualValues(t, 1, content.KindShort)
	assert.EqualValues(t, 2, content.KindLong)
}
