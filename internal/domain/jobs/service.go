package jobs

import "context"

type Service interface {
	RunScheduled(ctx context.Context) error
}
