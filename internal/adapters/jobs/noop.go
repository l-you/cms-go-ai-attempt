package jobs

import (
	"context"

	corejobs "github.com/RevoTale/humming-cms/runtime/jobs"
)

type noop struct{}

func NewNoop() corejobs.Service {
	return noop{}
}

func (noop) Publish(context.Context, corejobs.Message) error { return nil }
func (noop) ProviderName() string                            { return "nats-placeholder" }
