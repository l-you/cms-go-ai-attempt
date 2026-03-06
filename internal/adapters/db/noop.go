package db

import (
	"context"

	coredb "github.com/RevoTale/humming-cms/runtime/db"
)

type noop struct{}

type noopExec struct{}

func NewNoop() coredb.Service {
	return noop{}
}

func (noop) Executor() coredb.QueryExecutor {
	return noopExec{}
}

func (noop) DriverName() string {
	return "postgresql+bun (placeholder)"
}

func (noopExec) ExecStatic(context.Context, string, ...any) error { return nil }
func (noopExec) ScanOneStatic(context.Context, any, string, ...any) error {
	return nil
}
func (noopExec) ScanManyStatic(context.Context, any, string, ...any) error {
	return nil
}
