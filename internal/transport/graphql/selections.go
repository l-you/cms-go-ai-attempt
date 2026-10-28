package graphql

import (
	"context"

	"github.com/99designs/gqlgen/complexity"
	gql "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"

	"github.com/RevoTale/cms-go/internal/config"
)

type selectionBudgetExtension struct {
	limits config.Limits
	schema gql.ExecutableSchema
}

func (*selectionBudgetExtension) ExtensionName() string { return "SelectionBudgets" }

func (extension *selectionBudgetExtension) Validate(schema gql.ExecutableSchema) error {
	if schema == nil || !validLimits(extension.limits) {
		return optionsError{}
	}

	extension.schema = schema

	return nil
}

func (extension *selectionBudgetExtension) MutateOperationContext(
	ctx context.Context, operation *gql.OperationContext,
) *gqlerror.Error {
	err := checkSelections(operation.Operation.SelectionSet, operation.Doc.Fragments, extension.limits)
	if err != nil {
		return err
	}

	calculated := complexity.Calculate(ctx, extension.schema, operation.Operation, operation.Variables)
	if calculated > extension.limits.Complexity {
		return budgetError(codeComplexityLimit)
	}

	return nil
}

type selectionFrame struct {
	selections ast.SelectionSet
	depth      int
}

type selectionBudget struct {
	limits  config.Limits
	aliases int
	roots   int
	visited int
}

func checkSelections(
	selections ast.SelectionSet, fragments ast.FragmentDefinitionList, limits config.Limits,
) *gqlerror.Error {
	state := selectionBudget{limits: limits, aliases: 0, roots: 0, visited: 0}
	pending := []selectionFrame{{selections: selections, depth: 1}}

	for len(pending) != 0 {
		last := len(pending) - 1
		frame := pending[last]
		pending = pending[:last]

		for _, selection := range frame.selections {
			child, err := state.visit(selection, frame.depth, fragments)
			if err != nil {
				return err
			}

			if len(child.selections) != 0 {
				pending = append(pending, child)
			}
		}
	}

	return nil
}

func (state *selectionBudget) visit(
	selection ast.Selection, depth int, fragments ast.FragmentDefinitionList,
) (selectionFrame, *gqlerror.Error) {
	state.visited++
	if state.visited > state.limits.Complexity {
		return selectionFrame{}, budgetError(codeComplexityLimit)
	}

	switch node := selection.(type) {
	case *ast.Field:
		err := state.field(node, depth)
		if err != nil {
			return selectionFrame{}, err
		}

		return selectionFrame{selections: node.SelectionSet, depth: depth + 1}, nil
	case *ast.InlineFragment:
		return selectionFrame{selections: node.SelectionSet, depth: depth}, nil
	case *ast.FragmentSpread:
		fragment := fragments.ForName(node.Name)
		if fragment != nil {
			return selectionFrame{selections: fragment.SelectionSet, depth: depth}, nil
		}

		return selectionFrame{}, protocolError(codeBadRequest)
	default:
		return selectionFrame{}, protocolError(codeBadRequest)
	}
}

func (state *selectionBudget) field(field *ast.Field, depth int) *gqlerror.Error {
	if field.Alias != field.Name {
		state.aliases++
	}

	if depth == 1 {
		state.roots++
	}

	if depth > state.limits.Depth || state.aliases > state.limits.Aliases || state.roots > state.limits.RootFields {
		return budgetError(codeQueryLimit)
	}

	return nil
}
