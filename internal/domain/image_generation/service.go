package image_generation

import "context"

type Service interface {
	GenerateForPost(ctx context.Context, postID string) (mediaID string, err error)
}
