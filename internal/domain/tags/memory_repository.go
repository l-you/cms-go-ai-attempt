package tags

import "context"

type memoryRepository struct {
	items []Tag
}

func NewMemoryRepository(items []Tag) Repository {
	return memoryRepository{items: append([]Tag(nil), items...)}
}

func (m memoryRepository) ListAvailableByPostType(_ context.Context, _ string, _ string) ([]Tag, error) {
	return append([]Tag(nil), m.items...), nil
}
