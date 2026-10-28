package graphql

import (
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/lexer"
)

const parserTokenBudget = 10000

func syntaxBudget(query string, maximumNesting int) string {
	var source ast.Source

	source.Input = query
	scanner := lexer.New(&source)
	depth := 0

	for range parserTokenBudget {
		token, err := scanner.ReadToken()
		if err != nil {
			return codeBadRequest
		}

		if token.Kind == lexer.EOF {
			return ""
		}

		depth += syntaxDepthChange(token.Kind)
		if depth < 0 || depth > maximumNesting {
			return codeQueryLimit
		}
	}

	return codeQueryLimit
}

func syntaxDepthChange(kind lexer.Type) int {
	switch kind {
	case lexer.BraceL, lexer.BracketL, lexer.ParenL:
		return 1
	case lexer.BraceR, lexer.BracketR, lexer.ParenR:
		return -1
	case lexer.Invalid, lexer.EOF, lexer.Bang, lexer.Dollar, lexer.Amp, lexer.Spread, lexer.Colon, lexer.Equals,
		lexer.At, lexer.Pipe, lexer.Name, lexer.Int, lexer.Float, lexer.String, lexer.BlockString, lexer.Comment:
		return 0
	}

	return 0
}
