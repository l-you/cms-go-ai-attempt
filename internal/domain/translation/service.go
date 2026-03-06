package translation

import "context"

type Service interface {
	EnqueueDocumentTranslation(ctx context.Context, postID string, sourceLocale string, targetLocale string) error
}
