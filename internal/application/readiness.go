package application

import "context"

// Readiness is the local storage/schema probe; provider or worker health is not a read dependency.
type Readiness interface {
	Ready(ctx context.Context) error
}
