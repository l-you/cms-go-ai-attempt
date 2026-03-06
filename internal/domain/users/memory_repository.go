package users

import "context"

type memoryRepository struct {
	byID map[string]User
}

func NewMemoryRepository(items []User) Repository {
	return memoryRepository{
		byID: indexByID(items),
	}
}

func (m memoryRepository) GetByID(_ context.Context, id string) (*User, error) {
	item, found := m.byID[id]
	if !found {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

func indexByID(items []User) map[string]User {
	index := make(map[string]User, len(items))
	for _, item := range items {
		index[item.ID] = item
	}
	return index
}
