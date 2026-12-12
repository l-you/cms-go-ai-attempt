package markdown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/RevoTale/cms-go/internal/adapters/markdown"
	"github.com/RevoTale/cms-go/internal/core/content"
	"github.com/RevoTale/cms-go/internal/core/identifier"
)

const postID = "019f3850-0000-7000-8000-000000000015"
const externalID = "019f3850-0000-7000-8000-000000000016"

func TestReferencesMarkdownOrderAndRepeats(t *testing.T) {
	t.Parallel()

	source := "[one](micro_post://" + postID + ") [site](https://example.org) [two][out]\n\n" +
		"> [again](micro_post://" + postID + ")\n\n[out]: external_link://" + externalID
	post, err := identifier.Parse(postID)
	require.NoError(t, err)
	external, err := identifier.Parse(externalID)
	require.NoError(t, err)

	references, err := markdown.References(source)
	require.NoError(t, err)
	assert.Equal(t, []content.Reference{
		{Kind: content.InternalPostReference, Target: post},
		{Kind: content.ExternalLinkReference, Target: external},
		{Kind: content.InternalPostReference, Target: post},
	}, references)
}

func TestReferencesIgnoresNonLinkSyntax(t *testing.T) {
	t.Parallel()

	source := "`[code](micro_post://bad)`\n\n```\n[code](external_link://bad)\n```\n\n" +
		"[unused]: micro_post://bad\n\n![image](external_link://bad)\n\nmicro_post://bad"

	references, err := markdown.References(source)
	require.NoError(t, err)
	assert.Empty(t, references)
}

func TestReferencesRejectsInvalidReservedDestinations(t *testing.T) {
	t.Parallel()

	for _, destination := range []string{
		"micro_post://bad", "external_link://" + externalID + "#fragment",
		"MICRO_POST://" + postID, "external_link:missing-slashes",
		"micro_post://019f3850-0000-4000-8000-000000000015",
		"external_link://019F3850-0000-7000-8000-000000000016",
		"micro&#95;post://" + postID, "external\\_link://" + externalID,
	} {
		t.Run(destination, func(t *testing.T) {
			t.Parallel()

			references, err := markdown.References("[valid](micro_post://" + postID + ") [invalid](" +
				destination + ")")
			require.ErrorIs(t, err, content.ErrMarkdownReference)
			assert.Empty(t, references)

			var field content.MarkdownReferenceError

			require.ErrorAs(t, err, &field)
			assert.Equal(t, 1, field.LinkIndex)
		})
	}
}
