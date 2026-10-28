package quality

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"unicode/utf8"
)

// LimitRule identifies a source-size contract.
type LimitRule uint8

const (
	// RuleFileLength bounds the number of physical lines in a handwritten file.
	RuleFileLength LimitRule = 1
	// RuleLineLength bounds Unicode columns in one source line.
	RuleLineLength LimitRule = 2
	// RuleFunctionLength bounds physical lines in declarations and function literals.
	RuleFunctionLength LimitRule = 3

	maxGoFileLines     = 400
	maxGoLineColumns   = 120
	maxGoFunctionLines = 80
)

// Finding describes one source-size violation without including source content.
type Finding struct {
	Path    string
	Line    int
	Rule    LimitRule
	Actual  int
	Maximum int
}

// CheckGoLimits checks physical source sizes while respecting generated-file markers.
func CheckGoLimits(path string, source []byte) ([]Finding, error) {
	positions := token.NewFileSet()

	parsed, err := parser.ParseFile(positions, path, source, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}

	findings := make([]Finding, 0)
	if ast.IsGenerated(parsed) {
		return findings, nil
	}

	findings = append(findings, checkGoLines(path, string(source))...)

	ast.Inspect(parsed, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			start := positions.Position(node.Pos()).Line

			length := positions.Position(node.End()).Line - start + 1
			if length > maxGoFunctionLines {
				findings = append(findings, Finding{
					Path: path, Line: start, Rule: RuleFunctionLength,
					Actual: length, Maximum: maxGoFunctionLines,
				})
			}
		}

		return true
	})

	return findings, nil
}

func checkGoLines(path, source string) []Finding {
	findings := make([]Finding, 0)

	lines := strings.Split(strings.TrimSuffix(source, "\n"), "\n")
	if len(lines) > maxGoFileLines {
		findings = append(findings, Finding{
			Path: path, Line: 1, Rule: RuleFileLength, Actual: len(lines), Maximum: maxGoFileLines,
		})
	}

	for index, line := range lines {
		columns := utf8.RuneCountInString(line)
		if columns > maxGoLineColumns {
			findings = append(findings, Finding{
				Path: path, Line: index + 1, Rule: RuleLineLength, Actual: columns, Maximum: maxGoLineColumns,
			})
		}
	}

	return findings
}
