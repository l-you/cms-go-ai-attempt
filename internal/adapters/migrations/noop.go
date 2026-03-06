package migrations

import (
	"context"

	coremigrations "github.com/RevoTale/humming-cms/runtime/migrations"
)

type noop struct{}

func NewNoop() coremigrations.Service {
	return noop{}
}

func (noop) Apply(context.Context) error { return nil }
func (noop) Status(context.Context) (string, error) {
	return "not-applied", nil
}
