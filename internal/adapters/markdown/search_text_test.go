package markdown_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/RevoTale/cms-go/internal/adapters/markdown"
)

func TestSearchTextUsesVisibleMarkdownContent(t *testing.T) {
	t.Parallel()

	source := "# Ніч &amp; зорі\n\n" +
		"A **bright** [comet][ref] ![night sky](image-secret.png)\n" +
		"near <span>Earth</span> with `a &amp; b`.\n\n" +
		"- first\n- second\n\n" +
		"```hiddenlanguage\ncode()\n```\n\n" +
		"<div>unsafe-raw-block</div>\n\n" +
		"[ref]: https://hidden.example/path \"secret title\"\n"

	assert.Equal(t, "Ніч & зорі A bright comet night sky near Earth with a &amp; b. first second code()",
		markdown.SearchText(source))
}

func TestSearchTextKeepsInlineWordsAndDisplayedAutolinks(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "unbroken star*fish https://visible.example", markdown.SearchText(
		"un*broken* star\\*fish <https://visible.example>"))
	assert.Empty(t, markdown.SearchText("<!-- hidden -->\n\n[unused]: https://hidden.example"))
}
