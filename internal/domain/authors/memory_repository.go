package authors

import "context"

type memoryRepository struct {
	bySlug map[string]Author
}

func NewMemoryRepository(items []Author) Repository {
	return memoryRepository{
		bySlug: indexBySlug(items),
	}
}

func (m memoryRepository) GetBySlug(_ context.Context, slug string) (*Author, error) {
	item, found := m.bySlug[slug]
	if !found {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

func indexBySlug(items []Author) map[string]Author {
	index := make(map[string]Author, len(items))
	for _, item := range items {
		index[item.Slug] = item
	}
	return index
}
