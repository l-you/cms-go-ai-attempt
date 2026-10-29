package application

import (
	"context"
	"fmt"
	"sync"
)

type authenticationCache struct {
	once      sync.Once
	done      chan struct{}
	principal Principal
	err       error
}

func newOperationAuthentication(
	operation context.Context, service Authenticator, credential Credential,
) authenticationCallback {
	var cache authenticationCache

	cache.done = make(chan struct{})

	return func(ctx context.Context) (Principal, error) {
		if !credential.Valid() {
			return Principal{}, ErrUnauthenticated
		}

		cache.once.Do(func() { go cache.run(operation, service, credential) })

		select {
		case <-ctx.Done():
			return Principal{}, authenticationCancellation(ctx, operation)
		case <-operation.Done():
			return Principal{}, authenticationCancellation(ctx, operation)
		case <-cache.done:
		}

		err := authenticationCancellation(ctx, operation)
		if err != nil {
			return Principal{}, err
		}

		return cache.principal, cache.err
	}
}

func authenticationCancellation(caller, operation context.Context) error {
	if caller == nil {
		return errAuthConfiguration
	}

	err := caller.Err()
	if err != nil {
		return fmt.Errorf("authentication caller canceled: %w", err)
	}

	err = operation.Err()
	if err != nil {
		return fmt.Errorf("authentication operation canceled: %w", err)
	}

	return nil
}

func (cache *authenticationCache) run(ctx context.Context, service Authenticator, credential Credential) {
	defer close(cache.done)
	defer cache.recoverWorker()

	cache.principal, cache.err = service.Authenticate(ctx, credential)
}

func (cache *authenticationCache) recoverWorker() {
	if recover() != nil {
		cache.err = ErrAuthenticationFault
	}
}
