package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/util"
)

// SearchText extracts displayed Markdown text without loading an HTML renderer.
func SearchText(markdown string) string {
	source := []byte(markdown)

	var output strings.Builder

	// None of the walk actions return an error.
	_ = walkDocument(source, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if node.Type() == ast.TypeBlock {
			output.WriteByte(' ')
		}

		if entering {
			appendSearchNode(&output, source, node)
		}

		return ast.WalkContinue, nil
	})

	return strings.Join(strings.Fields(output.String()), " ")
}

func appendSearchNode(output *strings.Builder, source []byte, node ast.Node) {
	switch typed := node.(type) {
	case *ast.Text:
		value := typed.Value(source)
		if typed.Parent().Kind() != ast.KindCodeSpan && !typed.IsRaw() {
			value = util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(value)))
		}

		output.Write(value)

		if typed.SoftLineBreak() || typed.HardLineBreak() {
			output.WriteByte(' ')
		}
	case *ast.String:
		output.Write(typed.Value)
	case *ast.AutoLink:
		output.Write(typed.Label(source))
	case *ast.CodeBlock, *ast.FencedCodeBlock:
		for index := range node.Lines().Len() {
			segment := node.Lines().At(index)
			output.Write(segment.Value(source))
		}
	}
}
