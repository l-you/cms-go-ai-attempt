package graphql

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

import "github.com/RevoTale/go-cms-rewrite/internal/domain"

type Resolver struct {
	services domain.Services
}

func NewResolver(services domain.Services) *Resolver {
	return &Resolver{services: services}
}
