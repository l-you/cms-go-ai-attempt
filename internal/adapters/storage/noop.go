package storage

import (
	"context"

	corestorage "github.com/RevoTale/humming-cms/runtime/storage"
)

type noop struct{}

func NewNoop() corestorage.Service {
	return noop{}
}

func (noop) PutObject(_ context.Context, object corestorage.Object) (string, error) {
	return "/cdn/image/s3/placeholder/" + object.Key, nil
}

func (noop) DeleteObject(context.Context, string) error { return nil }
func (noop) ProviderName() string                       { return "s3-placeholder" }
