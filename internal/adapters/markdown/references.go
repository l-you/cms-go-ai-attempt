// Package markdown extracts structured data from canonical Markdown.
package markdown

import (
	"fmt"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/RevoTale/cms-go/internal/core/content"
)

// References returns reserved link occurrences in document order. It leaves the Markdown intact.
func References(source string) ([]content.Reference, error) {
	references := make([]content.Reference, 0)
	linkIndex := 0

	err := walkDocument([]byte(source), func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		link, found := node.(*ast.Link)
		if !entering || !found {
			return ast.WalkContinue, nil
		}

		raw := link.Destination
		decoded := util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations(raw)))

		reference, recognized, err := content.ParseReference(string(raw), string(decoded))
		if err != nil {
			return ast.WalkStop, content.MarkdownReferenceError{LinkIndex: linkIndex}
		}

		if recognized {
			references = append(references, reference)
		}

		linkIndex++

		return ast.WalkContinue, nil
	})
	if err != nil {
		return nil, err
	}

	return references, nil
}

func walkDocument(source []byte, visit ast.Walker) error {
	markdownParser := parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(parser.DefaultInlineParsers()...),
		parser.WithParagraphTransformers(parser.DefaultParagraphTransformers()...),
	)

	err := ast.Walk(markdownParser.Parse(text.NewReader(source)), visit)
	if err != nil {
		return fmt.Errorf("walk Markdown: %w", err)
	}

	return nil
}
