package capabilities

import (
	"context"

	corecaps "github.com/RevoTale/humming-cms/runtime/capabilities"
)

type allowAll struct{}

func NewAllowAll() corecaps.Service {
	return allowAll{}
}

func (allowAll) Can(context.Context, string, string, string) (bool, error) {
	return true, nil
}

func (allowAll) ProviderName() string {
	return "ory-keto (placeholder)"
}
